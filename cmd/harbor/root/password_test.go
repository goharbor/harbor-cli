// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package root_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/goharbor/go-client/pkg/harbor"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/cmd/harbor/root"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/goharbor/harbor-cli/pkg/views/password/change"
	helpers "github.com/goharbor/harbor-cli/test/helper"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingKeyring struct{}

func (f *failingKeyring) Set(_, _, _ string) error {
	return errors.New("keyring write failed")
}

func (f *failingKeyring) Get(_, _ string) (string, error) {
	return "", errors.New("keyring read failed")
}

func (f *failingKeyring) Delete(_, _ string) error {
	return errors.New("keyring delete failed")
}

func setupFakePasswordServer(
	t *testing.T,
	getUserHandler http.HandlerFunc,
	updatePasswordHandler http.HandlerFunc,
) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v2.0/users/current":
			if getUserHandler != nil {
				getUserHandler(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(&models.UserResp{
				UserID:   42,
				Username: "alice",
			})
		case r.Method == http.MethodPut && r.URL.Path == "/api/v2.0/users/42/password":
			if updatePasswordHandler != nil {
				updatePasswordHandler(w, r)
				return
			}
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	utils.ClientOnce = sync.Once{}
	utils.ClientOnce.Do(func() {})
	utils.ClientInstance = utils.GetClientByConfig(&harbor.ClientSetConfig{URL: srv.URL})
	utils.ClientErr = nil

	t.Cleanup(func() {
		srv.Close()
		utils.ClientOnce = sync.Once{}
		utils.ClientInstance = nil
		utils.ClientErr = nil
	})

	return srv
}

func TestPasswordCommand_Metadata(t *testing.T) {
	cmd := root.PasswordCommand()

	require.NotNil(t, cmd)
	assert.Equal(t, "password", cmd.Use)
	assert.Equal(t, "Change your password", cmd.Short)
	assert.NotNil(t, cmd.RunE)
	assert.NotNil(t, cmd.Args)
}

func TestUpdatePassword_ClientInitError(t *testing.T) {
	tempDir := t.TempDir()
	data := helpers.Initialize(t, tempDir)
	defer helpers.ConfigCleanup(t, data)

	utils.ClientOnce = sync.Once{}
	utils.ClientOnce.Do(func() {})
	utils.ClientInstance = nil
	utils.ClientErr = errors.New("client initialization failed")

	err := root.UpdatePassword(&change.PasswordChangeView{
		OldPassword: "OldPassword123!",
		NewPassword: "NewPassword123!",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "client initialization failed")
}

func TestUpdatePassword_GetCurrentUserError(t *testing.T) {
	tempDir := t.TempDir()
	data := helpers.Initialize(t, tempDir)
	defer helpers.ConfigCleanup(t, data)

	setupFakePasswordServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}, nil)

	err := root.UpdatePassword(&change.PasswordChangeView{
		OldPassword: "OldPassword123!",
		NewPassword: "NewPassword123!",
	})
	require.Error(t, err)
}

func TestUpdatePassword_UpdateUserPasswordError(t *testing.T) {
	tempDir := t.TempDir()
	data := helpers.Initialize(t, tempDir)
	defer helpers.ConfigCleanup(t, data)

	var receivedReq models.PasswordReq
	setupFakePasswordServer(t, nil, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&receivedReq)
		w.WriteHeader(http.StatusBadRequest)
	})

	err := root.UpdatePassword(&change.PasswordChangeView{
		OldPassword: "OldPassword123!",
		NewPassword: "NewPassword123!",
	})
	require.Error(t, err)
	assert.Equal(t, "OldPassword123!", receivedReq.OldPassword)
	assert.Equal(t, "NewPassword123!", receivedReq.NewPassword)
}

func TestUpdatePassword_EncryptionKeyError(t *testing.T) {
	tempDir := t.TempDir()
	data := helpers.Initialize(t, tempDir)
	defer helpers.ConfigCleanup(t, data)

	// Trigger keyringProviderOnce safely without touching the host keyring or disk,
	// then swap in failingKeyring so it is not overwritten.
	t.Setenv("HARBOR_ENCRYPTION_KEY", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	_ = utils.GenerateEncryptionKey()
	utils.SetKeyringProvider(&failingKeyring{})
	t.Cleanup(func() {
		utils.SetKeyringProvider(&utils.SystemKeyring{})
	})

	setupFakePasswordServer(t, nil, nil)

	err := root.UpdatePassword(&change.PasswordChangeView{
		OldPassword: "OldPassword123!",
		NewPassword: "NewPassword123!",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get encryption key")
}

func TestUpdatePassword_MissingCredentialError(t *testing.T) {
	tempDir := t.TempDir()
	data := helpers.Initialize(t, tempDir)
	defer helpers.ConfigCleanup(t, data)
	helpers.SetMockKeyring(t)

	setupFakePasswordServer(t, nil, nil)

	require.NoError(t, utils.SetCurrentHarborConfig(&utils.HarborConfig{
		CurrentCredentialName: "missing-cred",
		Credentials:           []utils.Credential{},
	}))

	err := root.UpdatePassword(&change.PasswordChangeView{
		OldPassword: "OldPassword123!",
		NewPassword: "NewPassword123!",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get credentials for 'missing-cred'")
}

func TestUpdatePassword_Success(t *testing.T) {
	tempDir := t.TempDir()
	data := helpers.Initialize(t, tempDir)
	defer helpers.ConfigCleanup(t, data)
	helpers.SetMockKeyring(t)

	var receivedReq models.PasswordReq
	srv := setupFakePasswordServer(t, nil, func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&receivedReq))
		w.WriteHeader(http.StatusOK)
	})

	require.NoError(t, utils.GenerateEncryptionKey())
	key, err := utils.GetEncryptionKey()
	require.NoError(t, err)

	oldEncrypted, err := utils.Encrypt(key, []byte("OldPassword123!"))
	require.NoError(t, err)

	require.NoError(t, utils.SetCurrentHarborConfig(&utils.HarborConfig{
		CurrentCredentialName: "test-cred",
		Credentials: []utils.Credential{
			{
				Name:          "test-cred",
				Username:      "alice",
				Password:      oldEncrypted,
				ServerAddress: srv.URL,
			},
		},
	}))

	err = root.UpdatePassword(&change.PasswordChangeView{
		OldPassword: "OldPassword123!",
		NewPassword: "NewPassword123!",
	})
	require.NoError(t, err)

	assert.Equal(t, "OldPassword123!", receivedReq.OldPassword)
	assert.Equal(t, "NewPassword123!", receivedReq.NewPassword)

	// Verify the updated credential was persisted and encrypted with the new password.
	v := viper.New()
	v.SetConfigFile(data.ConfigPath)
	v.SetConfigType("yaml")
	require.NoError(t, v.ReadInConfig())

	var updatedCfg utils.HarborConfig
	require.NoError(t, v.Unmarshal(&updatedCfg))
	require.Len(t, updatedCfg.Credentials, 1)

	updatedCred := updatedCfg.Credentials[0]
	assert.Equal(t, "test-cred", updatedCred.Name)
	assert.Equal(t, "alice", updatedCred.Username)
	assert.Equal(t, srv.URL, updatedCred.ServerAddress)
	assert.NotEqual(t, oldEncrypted, updatedCred.Password)

	decrypted, err := utils.Decrypt(key, updatedCred.Password)
	require.NoError(t, err)
	assert.Equal(t, "NewPassword123!", string(decrypted))
}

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
package configurations

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/goharbor/go-client/pkg/harbor"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const serverConfig = `{
	"auth_mode": {"value": "db_auth", "editable": true},
	"banner_message": {"value": "maintenance", "editable": true},
	"oidc_name": {"value": "", "editable": true},
	"primary_auth_mode": {"value": false, "editable": true},
	"self_registration": {"value": true, "editable": true},
	"session_timeout": {"value": 60, "editable": true},
	"token_expiration": {"value": 30, "editable": true}
}`

// applyConfig runs "config apply --yes" with the given file against a server
// that holds serverConfig. It returns what the command printed and the body of
// the update request, or "" if no update was sent.
func applyConfig(t *testing.T, fileName, content string) (output, sent string) {
	t.Helper()

	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			body, _ := io.ReadAll(r.Body)
			mu.Lock()
			sent = string(body)
			mu.Unlock()
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, serverConfig)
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

	dir := t.TempDir()
	configPath := filepath.Join(dir, fileName)
	require.NoError(t, os.WriteFile(configPath, []byte(content), 0o600))

	out, err := os.Create(filepath.Join(dir, "stdout"))
	require.NoError(t, err)
	stdout := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = stdout }()

	cmd := ApplyConfigCmd()
	cmd.SetArgs([]string{"-f", configPath, "--yes"})
	err = cmd.Execute()
	require.NoError(t, out.Close())
	require.NoError(t, err)

	printed, err := os.ReadFile(out.Name())
	require.NoError(t, err)

	mu.Lock()
	defer mu.Unlock()
	return string(printed), sent
}

func TestApplyConfigSendsFalseZeroAndEmptyValues(t *testing.T) {
	tests := []struct {
		name     string
		fileName string
		content  string
		field    string
		want     string
	}{
		{"false", "config.json", `{"self_registration": false}`, "SelfRegistration", `{"self_registration": false}`},
		{"zero", "config.json", `{"session_timeout": 0}`, "SessionTimeout", `{"session_timeout": 0}`},
		{"empty string", "config.json", `{"banner_message": ""}`, "BannerMessage", `{"banner_message": ""}`},
		{"false in YAML", "config.yaml", "selfregistration: false\n", "SelfRegistration", `{"self_registration": false}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, sent := applyConfig(t, tt.fileName, tt.content)
			require.NotEmpty(t, sent, "no update was sent, output: %s", output)
			assert.JSONEq(t, tt.want, sent)
			assert.Contains(t, output, "1 to modify")
			assert.Contains(t, output, tt.field)
		})
	}
}

func TestApplyConfigSkipsUnchangedValues(t *testing.T) {
	output, sent := applyConfig(t, "config.json",
		`{"oidc_name": "", "primary_auth_mode": false, "self_registration": true, "token_expiration": 30}`)

	assert.Empty(t, sent)
	assert.Contains(t, output, "No changes detected")
}

func TestApplyConfigPreviewListsOnlyFieldsInFile(t *testing.T) {
	output, _ := applyConfig(t, "config.json", `{"self_registration": false, "token_expiration": 45}`)

	assert.Contains(t, output, "2 to modify")
	assert.Contains(t, output, "SelfRegistration")
	assert.Contains(t, output, "TokenExpiration")
	assert.NotContains(t, output, "to remove")
	assert.NotContains(t, output, "SessionTimeout")
}

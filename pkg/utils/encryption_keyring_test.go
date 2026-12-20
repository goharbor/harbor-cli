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
package utils

import (
	"encoding/base64"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	errTestRead = errors.New("keychain locked")
	errTestSet  = errors.New("keychain write denied")
)

// recordingKeyring wraps MockKeyring so a test can make Get or Set fail and
// count the Set calls.
type recordingKeyring struct {
	*MockKeyring
	getErr error
	setErr error
	sets   int
}

func (r *recordingKeyring) Get(service, user string) (string, error) {
	if r.getErr != nil {
		return "", r.getErr
	}
	return r.MockKeyring.Get(service, user)
}

func (r *recordingKeyring) Set(service, user, password string) error {
	r.sets++
	if r.setErr != nil {
		return r.setErr
	}
	return r.MockKeyring.Set(service, user, password)
}

// saveKeyringState puts the package-level keyring state back as the test found
// it, including the lazy-init Once, so later tests still initialise normally.
func saveKeyringState(t *testing.T) {
	t.Helper()
	prev := keyringProvider
	t.Cleanup(func() {
		keyringProvider = prev
		keyringProviderOnce = sync.Once{}
		if prev != nil {
			keyringProviderOnce.Do(func() {})
		}
	})
}

// useKeyring installs p as the keyring provider for the duration of the test.
func useKeyring(t *testing.T, p KeyringProvider) {
	t.Helper()
	saveKeyringState(t)
	SetKeyringProvider(p)
}

func newRecordingKeyring(t *testing.T) *recordingKeyring {
	t.Helper()
	r := &recordingKeyring{MockKeyring: NewMockKeyring()}
	useKeyring(t, r)
	return r
}

func TestGenerateEncryptionKey_KeepsExistingKey(t *testing.T) {
	r := newRecordingKeyring(t)
	require.NoError(t, r.MockKeyring.Set(KeyringService, KeyringUser, "existing-key"))

	require.NoError(t, GenerateEncryptionKey())

	assert.Zero(t, r.sets)
	got, err := r.MockKeyring.Get(KeyringService, KeyringUser)
	require.NoError(t, err)
	assert.Equal(t, "existing-key", got)
}

func TestGenerateEncryptionKey_GeneratesWhenNotFound(t *testing.T) {
	r := newRecordingKeyring(t)

	require.NoError(t, GenerateEncryptionKey())

	assert.Equal(t, 1, r.sets)
	stored, err := r.MockKeyring.Get(KeyringService, KeyringUser)
	require.NoError(t, err)
	key, err := base64.StdEncoding.DecodeString(stored)
	require.NoError(t, err)
	assert.Len(t, key, 32)
}

func TestGenerateEncryptionKey_ReadErrorKeepsExistingKey(t *testing.T) {
	r := newRecordingKeyring(t)
	require.NoError(t, r.MockKeyring.Set(KeyringService, KeyringUser, "existing-key"))
	r.getErr = errTestRead

	err := GenerateEncryptionKey()

	require.ErrorIs(t, err, errTestRead)
	assert.Zero(t, r.sets)
	got, getErr := r.MockKeyring.Get(KeyringService, KeyringUser)
	require.NoError(t, getErr)
	assert.Equal(t, "existing-key", got)
}

func TestGetEncryptionKey_ReadErrorKeepsExistingKey(t *testing.T) {
	r := newRecordingKeyring(t)
	require.NoError(t, r.MockKeyring.Set(KeyringService, KeyringUser, "existing-key"))
	r.getErr = errTestRead

	key, err := GetEncryptionKey()

	require.ErrorIs(t, err, errTestRead)
	assert.Nil(t, key)
	assert.Zero(t, r.sets)
}

func TestGetEncryptionKey_GenerateFailureKeepsCause(t *testing.T) {
	r := newRecordingKeyring(t)
	r.setErr = errTestSet

	key, err := GetEncryptionKey()

	require.ErrorIs(t, err, errTestSet)
	assert.NotContains(t, err.Error(), "%!w")
	assert.Nil(t, key)
}

func TestSetKeyringProvider_NotReplacedByLazyInit(t *testing.T) {
	// With the variable set, lazy init cannot reach the system keyring.
	t.Setenv("HARBOR_ENCRYPTION_KEY", "unused")
	saveKeyringState(t)
	keyringProviderOnce = sync.Once{}

	mock := NewMockKeyring()
	SetKeyringProvider(mock)
	ensureKeyringProvider()

	assert.Same(t, mock, keyringProvider)
}

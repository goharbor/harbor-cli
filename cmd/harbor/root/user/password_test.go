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
package user

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubPasswordInput stubs the password prompt and returns its read count.
func stubPasswordInput(t *testing.T, password string) *int {
	t.Helper()
	reads := 0
	orig := readPassword
	readPassword = func(int) ([]byte, error) {
		reads++
		return []byte(password), nil
	}
	t.Cleanup(func() { readPassword = orig })
	return &reads
}

func runUserPassword(args ...string) error {
	cmd := UserPasswordChangeCmd()
	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	return cmd.Execute()
}

func TestUserPasswordByUserIDResetsPassword(t *testing.T) {
	f := useFakeUserServer(t, map[string]int64{"alice": 7})
	reads := stubPasswordInput(t, "NewPassw0rd")

	require.NoError(t, runUserPassword("--user-id", "7", "--password-stdin"))

	assert.Equal(t, 2, *reads, "new password and confirmation should both be read")
	assert.Equal(t, map[int64]string{7: "NewPassw0rd"}, f.passwordResets)
}

func TestUserPasswordUnknownUserIDFailsBeforePrompt(t *testing.T) {
	f := useFakeUserServer(t, map[string]int64{"alice": 7})
	reads := stubPasswordInput(t, "NewPassw0rd")

	err := runUserPassword("--user-id", "999", "--password-stdin")
	require.Error(t, err)
	assert.Equal(t, "failed to get user id for '999': user 999 not found", err.Error())
	assert.Zero(t, *reads, "the password should not be asked for an unknown user")
	assert.Empty(t, f.passwordResets)
}

func TestUserPasswordUserIDLookupForbidden(t *testing.T) {
	f := useFakeUserServer(t, map[string]int64{"alice": 7})
	f.forbidden = true
	reads := stubPasswordInput(t, "NewPassw0rd")

	err := runUserPassword("--user-id", "7", "--password-stdin")
	require.Error(t, err)
	assert.Equal(t, passwordForbiddenMsg, err.Error())
	assert.Zero(t, *reads, "the password should not be asked when the lookup is forbidden")
	assert.Empty(t, f.passwordResets)
}

func TestUserPasswordChangeCmd_Metadata(t *testing.T) {
	cmd := UserPasswordChangeCmd()

	if cmd == nil {
		t.Fatal("command should not be nil")
	}

	if cmd.Use != "password" {
		t.Fatalf("expected command 'password', got %s", cmd.Use)
	}

	if cmd.Short == "" {
		t.Fatal("Short description should not be empty")
	}
}

func TestUserPasswordChangeCmd_RunExists(t *testing.T) {
	cmd := UserPasswordChangeCmd()

	if cmd.RunE == nil {
		t.Fatal("Run function should be defined")
	}
}

func TestUserPasswordChangeCmd_IsCobraCommand(t *testing.T) {
	cmd := UserPasswordChangeCmd()

	if _, ok := interface{}(cmd).(*cobra.Command); !ok {
		t.Fatal("expected cobra command")
	}
}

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
package cve

import (
	"bytes"
	"errors"
	"testing"

	"github.com/goharbor/harbor-cli/pkg/views/cveallowlist/update"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddCveAllowlistCommand_NonInteractive(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantView update.UpdateView
	}{
		{
			name: "cveid only",
			args: []string{"--cveid", "CVE-2024-1234,CVE-2024-5678"},
			wantView: update.UpdateView{
				CveId:      "CVE-2024-1234,CVE-2024-5678",
				IsExpire:   false,
				ExpireDate: "",
			},
		},
		{
			name: "with expiration",
			args: []string{"-n", "CVE-2024-1234", "-i", "-d", "2028-02-29"},
			wantView: update.UpdateView{
				CveId:      "CVE-2024-1234",
				IsExpire:   true,
				ExpireDate: "2028-02-29",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := updateSystemCve
			t.Cleanup(func() { updateSystemCve = orig })

			var called bool
			var got update.UpdateView
			updateSystemCve = func(v update.UpdateView) error {
				called = true
				got = v
				return nil
			}

			cmd := AddCveAllowlistCommand()
			var buf bytes.Buffer
			cmd.SetOut(&buf)
			cmd.SetErr(&buf)
			cmd.SetArgs(tt.args)

			require.NoError(t, cmd.Execute())
			assert.True(t, called)
			assert.Equal(t, tt.wantView, got)
		})
	}
}

func TestAddCveAllowlistCommand_ValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "empty cveid flag",
			args:    []string{"--cveid", "   "},
			wantErr: "--cveid cannot be empty",
		},
		{
			name:    "isexpire without expiredate",
			args:    []string{"--cveid", "CVE-2024-1234", "--isexpire"},
			wantErr: "--expiredate is required when --isexpire is set",
		},
		{
			name:    "expiredate without isexpire",
			args:    []string{"--cveid", "CVE-2024-1234", "--expiredate", "2028-02-29"},
			wantErr: "--isexpire must be set when --expiredate is provided",
		},
		{
			name:    "expiredate without isexpire or cveid",
			args:    []string{"--expiredate", "2028-02-29"},
			wantErr: "--isexpire must be set when --expiredate is provided",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orig := updateSystemCve
			t.Cleanup(func() { updateSystemCve = orig })

			called := false
			updateSystemCve = func(update.UpdateView) error {
				called = true
				return nil
			}

			cmd := AddCveAllowlistCommand()
			var buf bytes.Buffer
			cmd.SetOut(&buf)
			cmd.SetErr(&buf)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
			assert.False(t, called)
		})
	}
}

func TestAddCveAllowlistCommand_APIErrorPropagates(t *testing.T) {
	orig := updateSystemCve
	t.Cleanup(func() { updateSystemCve = orig })

	updateSystemCve = func(update.UpdateView) error {
		return errors.New("api failure")
	}

	cmd := AddCveAllowlistCommand()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"--cveid", "CVE-2024-1234"})

	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to add cveallowlist: api failure")
}

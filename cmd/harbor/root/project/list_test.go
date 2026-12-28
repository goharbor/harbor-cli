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

package project

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/project"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/testutil"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestListProjectCommand_Errors tests the custom validations we perform in the command,
// testing of query builder and API response will be delegated to their respective places
func TestListProjectCommand_Errors(t *testing.T) {
	tests := []struct {
		name        string
		flags       []string
		expectError bool
	}{
		{
			name:        "negative page size",
			flags:       []string{"--page-size", "-1"},
			expectError: true,
		},
		{
			name:        "page size too large",
			flags:       []string{"--page-size", "101"},
			expectError: true,
		},
		{
			name:        "conflicting private and public flags",
			flags:       []string{"--private", "--public"},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := testutil.TestCmd(t, ListProjectCommand, tt.flags...)

			if tt.expectError && err == nil {
				t.Fatalf("expected error but got nil")
			}

			if !tt.expectError && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	defer func() {
		os.Stdout = orig
	}()

	fn()

	require.NoError(t, w.Close())
	var buf bytes.Buffer
	_, err = io.Copy(&buf, r)
	require.NoError(t, err)
	require.NoError(t, r.Close())
	return buf.String()
}

func TestListProjectCommand_EmptyResultOutputFormats(t *testing.T) {
	origAll := listAllProjectsFunc
	origList := listProjectFunc
	origFormat := viper.GetString("output-format")
	t.Cleanup(func() {
		listAllProjectsFunc = origAll
		listProjectFunc = origList
		viper.Set("output-format", origFormat)
	})

	emptyStub := func(...api.ListFlags) (project.ListProjectsOK, error) {
		return project.ListProjectsOK{Payload: []*models.Project{}}, nil
	}
	nilStub := func(...api.ListFlags) (project.ListProjectsOK, error) {
		return project.ListProjectsOK{Payload: nil}, nil
	}

	tests := []struct {
		name       string
		stub       func(...api.ListFlags) (project.ListProjectsOK, error)
		flags      []string
		format     string
		wantOut    string
		wantErrSub string
	}{
		{
			name:    "empty results with json prints empty JSON array",
			stub:    emptyStub,
			flags:   []string{"--name", "missing"},
			format:  "json",
			wantOut: "[]",
		},
		{
			name:    "nil payload with json prints empty JSON array",
			stub:    nilStub,
			flags:   []string{"--page-size", "10"},
			format:  "json",
			wantOut: "[]",
		},
		{
			name:    "empty public results with yaml prints empty YAML list",
			stub:    emptyStub,
			flags:   []string{"--public"},
			format:  "yaml",
			wantOut: "[]",
		},
		{
			name:    "empty results with default view prints friendly message",
			stub:    emptyStub,
			flags:   nil,
			format:  "",
			wantOut: "No projects found",
		},
		{
			name:       "empty results with unsupported format returns error",
			stub:       emptyStub,
			flags:      nil,
			format:     "bogus",
			wantErrSub: "unable to output in the specified 'bogus' format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listAllProjectsFunc = tt.stub
			listProjectFunc = tt.stub
			viper.Set("output-format", tt.format)

			var execErr error
			out := captureStdout(t, func() {
				cmd := ListProjectCommand()
				cmd.SetArgs(tt.flags)
				execErr = cmd.Execute()
			})

			if tt.wantErrSub != "" {
				require.Error(t, execErr)
				assert.Contains(t, execErr.Error(), tt.wantErrSub)
				return
			}
			require.NoError(t, execErr)
			assert.Equal(t, tt.wantOut, strings.TrimSpace(out))
		})
	}
}

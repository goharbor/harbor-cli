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
package queues

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/jobservice"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

func TestListCommand_EmptyResponseOutputFormats(t *testing.T) {
	origList := listJobQueues
	origFormat := viper.GetString("output-format")
	t.Cleanup(func() {
		listJobQueues = origList
		viper.Set("output-format", origFormat)
	})

	tests := []struct {
		name       string
		resp       *jobservice.ListJobQueuesOK
		format     string
		wantOut    string
		wantErrSub string
	}{
		{
			name:    "empty slice with json format prints empty JSON array",
			resp:    &jobservice.ListJobQueuesOK{Payload: []*models.JobQueue{}},
			format:  "json",
			wantOut: "[]",
		},
		{
			name:    "nil response with json format prints empty JSON array",
			resp:    nil,
			format:  "json",
			wantOut: "[]",
		},
		{
			name:    "nil payload with yaml format prints empty YAML list",
			resp:    &jobservice.ListJobQueuesOK{Payload: nil},
			format:  "yaml",
			wantOut: "[]",
		},
		{
			name:    "empty slice with default table format prints friendly message",
			resp:    &jobservice.ListJobQueuesOK{Payload: []*models.JobQueue{}},
			format:  "",
			wantOut: "No job queues found.",
		},
		{
			name:       "empty slice with invalid format returns error",
			resp:       &jobservice.ListJobQueuesOK{Payload: []*models.JobQueue{}},
			format:     "invalid-fmt",
			wantErrSub: "unable to output in the specified 'invalid-fmt' format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listJobQueues = func() (*jobservice.ListJobQueuesOK, error) {
				return tt.resp, nil
			}
			viper.Set("output-format", tt.format)

			var execErr error
			out := captureStdout(t, func() {
				cmd := ListCommand()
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

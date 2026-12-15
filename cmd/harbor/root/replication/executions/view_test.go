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
package executions

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"

	v2client "github.com/goharbor/go-client/pkg/sdk/v2.0/client"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

type viewTransport func(*http.Request) (*http.Response, error)

func (f viewTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestViewCommandTasks(t *testing.T) {
	const executionPath = "/api/v2.0/replication/executions/42"
	for _, format := range []string{"json", "yaml"} {
		for _, tc := range []struct {
			name            string
			flags           []string
			executionStatus int
			tasksStatus     int
			wantTasks       bool
			wantError       string
		}{
			{"no_tasks_skips_failing_endpoint", []string{"--no-tasks"}, 200, 500, false, ""},
			{"default_includes_tasks", nil, 200, 200, true, ""},
			{"explicit_false_includes_tasks", []string{"--no-tasks=false"}, 200, 200, true, ""},
			{"default_reports_task_failure", nil, 200, 500, true, "failed to list replication tasks: task endpoint unavailable"},
			{"no_tasks_reports_execution_failure", []string{"--no-tasks"}, 500, 200, false, "failed to get replication execution: execution endpoint unavailable"},
			{"default_reports_execution_failure", nil, 500, 200, false, "failed to get replication execution: execution endpoint unavailable"},
		} {
			t.Run(format+"/"+tc.name, func(t *testing.T) {
				var paths []string
				transport := viewTransport(func(r *http.Request) (*http.Response, error) {
					paths = append(paths, r.URL.Path)
					assert.Equal(t, http.MethodGet, r.Method)
					status, body := tc.executionStatus, `{"id":42,"status":"Succeed"}`
					switch r.URL.Path {
					case executionPath:
						if status != http.StatusOK {
							body = `{"errors":[{"code":"UNKNOWN","message":"execution endpoint unavailable"}]}`
						}
					case executionPath + "/tasks":
						status, body = tc.tasksStatus, `[{"id":7,"execution_id":42,"status":"Succeed"}]`
						if status != http.StatusOK {
							body = `{"errors":[{"code":"UNKNOWN","message":"task endpoint unavailable"}]}`
						}
					default:
						t.Errorf("unexpected request: %s", r.URL.Path)
						status, body = http.StatusNotFound, `{}`
					}
					return &http.Response{
						StatusCode: status,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(body)),
						Request:    r,
					}, nil
				})

				utils.ClientOnce = sync.Once{}
				utils.ClientOnce.Do(func() {})
				utils.ClientInstance = v2client.New(v2client.Config{Transport: transport})
				utils.ClientErr = nil
				previousFormat := viper.Get("output-format")
				viper.Set("output-format", format)
				t.Cleanup(func() {
					utils.ClientOnce = sync.Once{}
					utils.ClientInstance = nil
					utils.ClientErr = nil
					viper.Set("output-format", previousFormat)
				})

				output, err := os.CreateTemp(t.TempDir(), "view-output")
				require.NoError(t, err)
				previousStdout := os.Stdout
				os.Stdout = output
				t.Cleanup(func() {
					os.Stdout = previousStdout
					_ = output.Close()
				})

				cmd := ViewCommand()
				cmd.SetOut(io.Discard)
				cmd.SetErr(io.Discard)
				cmd.SetArgs(append([]string{"42"}, tc.flags...))
				err = cmd.Execute()
				wantPaths := []string{executionPath}
				if tc.wantTasks {
					wantPaths = append(wantPaths, executionPath+"/tasks")
				}
				assert.Equal(t, wantPaths, paths)
				if tc.wantError != "" {
					require.EqualError(t, err, tc.wantError)
					return
				}
				require.NoError(t, err)
				_, err = output.Seek(0, io.SeekStart)
				require.NoError(t, err)
				body, err := io.ReadAll(output)
				require.NoError(t, err)
				if tc.wantTasks {
					var got ExecutionsAndTasks
					if format == "json" {
						require.NoError(t, json.Unmarshal(body, &got))
					} else {
						require.NoError(t, yaml.Unmarshal(body, &got))
					}
					require.NotNil(t, got.Execution)
					assert.EqualValues(t, 42, got.Execution.ID)
					require.Contains(t, got.Tasks, int64(7))
					assert.EqualValues(t, 42, got.Tasks[7].ExecutionID)
				} else {
					var got map[string]any
					if format == "json" {
						require.NoError(t, json.Unmarshal(body, &got))
					} else {
						require.NoError(t, yaml.Unmarshal(body, &got))
					}
					assert.EqualValues(t, 42, got["id"])
					assert.Equal(t, "Succeed", got["status"])
					assert.NotContains(t, got, "execution")
					assert.NotContains(t, got, "tasks")
				}
			})
		}
	}
}

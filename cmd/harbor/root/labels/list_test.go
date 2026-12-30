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
package labels

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/goharbor/go-client/pkg/harbor"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func runLabelList(t *testing.T, format string, status int, body string) (string, error) {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v2.0/labels", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	defer srv.Close()

	utils.ClientOnce = sync.Once{}
	utils.ClientOnce.Do(func() {})
	utils.ClientInstance = utils.GetClientByConfig(&harbor.ClientSetConfig{URL: srv.URL})
	utils.ClientErr = nil
	previousFormat := viper.Get("output-format")
	viper.Set("output-format", format)
	t.Cleanup(func() {
		utils.ClientOnce = sync.Once{}
		utils.ClientInstance = nil
		utils.ClientErr = nil
		viper.Set("output-format", previousFormat)
	})

	// PrintFormat writes directly to stdout, while the command uses Cobra's output.
	output, err := os.CreateTemp(t.TempDir(), "label-list")
	require.NoError(t, err)
	previousStdout := os.Stdout
	os.Stdout = output
	defer func() {
		os.Stdout = previousStdout
		_ = output.Close()
	}()

	cmd := ListLabelCommand()
	cmd.SetOut(output)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--global"})
	cmd.SilenceUsage = true
	cmdErr := cmd.Execute()

	_, err = output.Seek(0, io.SeekStart)
	require.NoError(t, err)
	data, err := io.ReadAll(output)
	require.NoError(t, err)
	return string(data), cmdErr
}

func TestListLabelCommand_Empty(t *testing.T) {
	tests := []struct {
		name   string
		format string
		body   string
	}{
		{"default", "", "[]"},
		{"json", "json", "[]"},
		{"json_null", "json", "null"},
		{"yaml", "yaml", "[]"},
		{"yaml_null", "yaml", "null"},
		{"csv", "csv", "[]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := runLabelList(t, tt.format, http.StatusOK, tt.body)
			require.NoError(t, err)

			switch tt.format {
			case "json":
				assert.JSONEq(t, `{"Link":"","XTotalCount":0,"Payload":[]}`, output)
			case "yaml":
				assert.YAMLEq(t, "link: \"\"\nxtotalcount: 0\npayload: []", output)
			case "csv":
				records, err := csv.NewReader(strings.NewReader(output)).ReadAll()
				require.NoError(t, err)
				require.Len(t, records, 1)
				assert.Contains(t, records[0], "Name")
			default:
				assert.Equal(t, "No labels found\n", output)
			}
		})
	}
}

func TestListLabelCommand_JSONWithLabels(t *testing.T) {
	output, err := runLabelList(t, "json", http.StatusOK, `[{"id":1,"name":"prod"}]`)
	require.NoError(t, err)

	var got struct {
		Payload []struct{ Name string }
	}
	require.NoError(t, json.Unmarshal([]byte(output), &got))
	require.Len(t, got.Payload, 1)
	assert.Equal(t, "prod", got.Payload[0].Name)
}

func TestListLabelCommand_APIError(t *testing.T) {
	output, err := runLabelList(t, "json", http.StatusInternalServerError,
		`{"errors":[{"code":"UNKNOWN","message":"failed to list labels"}]}`)
	require.ErrorContains(t, err, "failed to get label list")
	assert.Empty(t, output)
}

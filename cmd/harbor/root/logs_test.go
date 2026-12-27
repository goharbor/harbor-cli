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
package root

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/goharbor/go-client/pkg/harbor"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func useFakeAuditLogServer(t *testing.T, payload []*models.AuditLogExt) {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/v2.0/auditlog-exts" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(payload)
			return
		}
		w.WriteHeader(http.StatusNotFound)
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
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	origStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w

	defer func() {
		os.Stdout = origStdout
		_ = r.Close()
	}()

	fn()

	require.NoError(t, w.Close())
	out, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(out)
}

func TestLogsCommand_RefreshIntervalWithoutFollowWritesWarningToStderr(t *testing.T) {
	useFakeAuditLogServer(t, []*models.AuditLogExt{})

	prevFormat := viper.Get("output-format")
	viper.Set("output-format", "json")
	t.Cleanup(func() {
		viper.Set("output-format", prevFormat)
	})

	cmd := Logs()
	var errBuf bytes.Buffer
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"--refresh-interval", "2s"})

	var execErr error
	stdout := captureStdout(t, func() {
		execErr = cmd.Execute()
	})

	require.NoError(t, execErr)
	assert.Contains(t, errBuf.String(), "The --refresh-interval flag is only applicable when using --follow. It will be ignored.")
	assert.NotContains(t, stdout, "--refresh-interval")

	var decoded []models.AuditLogExt
	require.NoError(t, json.Unmarshal([]byte(stdout), &decoded), "stdout must be valid JSON, got: %q", stdout)
	assert.Empty(t, decoded)
}

func TestLogsCommand_WithoutRefreshIntervalNoWarningOnStderr(t *testing.T) {
	useFakeAuditLogServer(t, []*models.AuditLogExt{})

	prevFormat := viper.Get("output-format")
	viper.Set("output-format", "json")
	t.Cleanup(func() {
		viper.Set("output-format", prevFormat)
	})

	cmd := Logs()
	var errBuf bytes.Buffer
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{})

	var execErr error
	stdout := captureStdout(t, func() {
		execErr = cmd.Execute()
	})

	require.NoError(t, execErr)
	assert.Empty(t, errBuf.String())

	var decoded []models.AuditLogExt
	require.NoError(t, json.Unmarshal([]byte(stdout), &decoded), "stdout must be valid JSON, got: %q", stdout)
	assert.Empty(t, decoded)
}

func TestLogsCommand_InvalidFlags(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "page less than 1", args: []string{"--page", "0"}, wantErr: "page number must be greater than or equal to 1"},
		{name: "negative page size", args: []string{"--page-size", "-1"}, wantErr: "page size must be greater than or equal to 0"},
		{name: "page size above 100", args: []string{"--page-size", "101"}, wantErr: "page size should be less than or equal to 100"},
		{name: "invalid refresh interval", args: []string{"--follow", "--refresh-interval", "notaduration"}, wantErr: "invalid refresh interval"},
		{name: "refresh interval too small", args: []string{"--follow", "--refresh-interval", "100ms"}, wantErr: "refresh-interval must be at least 500ms"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := Logs()
			var errBuf bytes.Buffer
			cmd.SetOut(&errBuf)
			cmd.SetErr(&errBuf)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

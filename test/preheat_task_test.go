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
package test

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/goharbor/go-client/pkg/harbor"
	"github.com/goharbor/harbor-cli/cmd/harbor/root/project"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreheatTasks(t *testing.T) {
	const path = "/api/v2.0/projects/library/preheat/policies/warm-cache/executions/42/tasks"
	const logText = "resolving image, tag \"v1\"\ncache hit"
	const selectionPath = "/api/v2.0/projects/library/preheat/policies/warm-cache/executions/43/tasks"
	logs := map[string]struct{ text, csvCell string }{
		"17": {logText, logText},
		"19": {"=status", "log: =status"},
		"20": {"+", "log: +"},
		"21": {"-progress", "log: -progress"},
		"22": {"@phase", "log: @phase"},
		"23": {" \tready", "log:  \tready"},
		"24": {"\rphase", "log: \rphase"},
		"25": {"\nphase", "log: \nphase"},
		"26": {" \ufeff＝status", "log:  \ufeff＝status"},
		"27": {"  ready\n=progress", "  ready\n=progress"},
		"28": {"", ""},
	}
	mux := http.NewServeMux()
	for id, entry := range logs {
		mux.HandleFunc("GET "+path+"/"+id+"/logs", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain")
			_, err := io.WriteString(w, entry.text)
			assert.NoError(t, err)
		})
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2.0/projects/9":
			assert.Equal(t, "false", r.Header.Get("X-Is-Resource-Name"))
			fmt.Fprint(w, `{"project_id":9,"name":"library"}`)
		case path:
			if r.URL.Query().Get("page_size") == "100" {
				fmt.Fprint(w, "[]")
				return
			}
			assert.Equal(t, "2", r.URL.Query().Get("page"))
			assert.Equal(t, "3", r.URL.Query().Get("page_size"))
			assert.Equal(t, "status=Success", r.URL.Query().Get("q"))
			assert.Equal(t, "-id", r.URL.Query().Get("sort"))
			fmt.Fprint(w, `[{"id":17,"status":"Success","extra_attrs":{"artifact":"library/app:v1"}}]`)
		case selectionPath:
			assert.Equal(t, "1", r.URL.Query().Get("page"))
			assert.Equal(t, "100", r.URL.Query().Get("page_size"))
			fmt.Fprint(w, `[{"id":17},{"id":96}]`)
		case selectionPath + "/96/logs":
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprint(w, "selected task 96")
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"errors":[{"code":"NOT_FOUND","message":"task not found"}]}`)
		}
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	utils.ClientOnce.Do(func() {
		utils.ClientInstance = utils.GetClientByConfig(&harbor.ClientSetConfig{URL: server.URL})
	})
	t.Cleanup(func() {
		utils.ClientInstance = nil
		utils.ClientOnce = sync.Once{}
	})

	run := func(args ...string) (string, error) {
		cmd := project.Preheat()
		cmd.SetArgs(append([]string{"task"}, args...))
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SilenceErrors = true
		cmd.SilenceUsage = true
		err := cmd.Execute()
		return out.String(), err
	}

	out, err := run("list", "9", "warm-cache", "42", "--id", "--page", "2", "--page-size", "3", "-q", "status=Success", "--sort=-id")
	require.NoError(t, err)
	assert.Contains(t, out, "library/app:v1")
	assert.Contains(t, out, "Success")

	out, err = run("log", "library", "warm-cache", "42", "17")
	require.NoError(t, err)
	assert.Equal(t, logText, out)
	out, err = run("log", "library", "warm-cache", "42", "19")
	require.NoError(t, err)
	assert.Equal(t, "=status", out)

	t.Run("select second task", func(t *testing.T) {
		t.Setenv("TERM", "dumb") // The accessible prompt accepts a numbered option.
		input, writer, err := os.Pipe()
		require.NoError(t, err)
		defer input.Close()
		_, err = io.WriteString(writer, "2\n")
		require.NoError(t, writer.Close())
		require.NoError(t, err)

		previous := os.Stdin
		os.Stdin = input
		defer func() { os.Stdin = previous }()

		output, err := run("log", "library", "warm-cache", "43")
		require.NoError(t, err)
		assert.Equal(t, "selected task 96", output)
	})

	t.Run("CSV log", func(t *testing.T) {
		previous := viper.Get("output-format")
		viper.Set("output-format", "csv")
		t.Cleanup(func() { viper.Set("output-format", previous) })

		for id, entry := range logs {
			t.Run(id, func(t *testing.T) {
				output, err := run("log", "library", "warm-cache", "42", id)
				require.NoError(t, err)
				records, err := csv.NewReader(strings.NewReader(output)).ReadAll()
				require.NoError(t, err)
				assert.Equal(t, [][]string{{"task_id", "log"}, {id, entry.csvCell}}, records)
			})
		}
	})

	_, err = run("log", "library", "warm-cache", "42")
	require.ErrorContains(t, err, "no preheat tasks")
	_, err = run("log", "library", "warm-cache", "42", "18")
	require.ErrorContains(t, err, "task not found")
	for _, args := range [][]string{
		{"list", "--id"},
		{"list", "library", "warm-cache", "x"},
		{"list", "library", "warm-cache", "42", "--page-size", "0"},
		{"log", "--", "library", "warm-cache", "42", "-1"},
	} {
		_, err := run(args...)
		assert.Error(t, err, "args: %v", args)
	}
}

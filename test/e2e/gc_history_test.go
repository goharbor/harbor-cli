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
//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const gcPath = "/api/v2.0/system/gc"

// gcRun is the subset of Harbor's GC history entry the tests need.
type gcRun struct {
	ID            int64  `json:"id"`
	JobKind       string `json:"job_kind"`
	JobParameters string `json:"job_parameters"`
}

// startDryRunGC starts a manual GC that deletes nothing. Harbor answers 409
// while another GC is still running, which is fine for these tests.
func startDryRunGC(t *testing.T) {
	t.Helper()

	body, err := json.Marshal(map[string]any{
		"schedule":   map[string]string{"type": "Manual"},
		"parameters": map[string]any{"dry_run": true},
	})
	require.NoError(t, err)

	req, err := http.NewRequest(http.MethodPost, Server()+gcPath+"/schedule", bytes.NewReader(body))
	require.NoError(t, err)
	req.SetBasicAuth(Username(), Password())
	req.Header.Set("Content-Type", "application/json")

	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	require.NoError(t, err)
	_ = resp.Body.Close()
	require.Contains(t, []int{http.StatusCreated, http.StatusConflict}, resp.StatusCode, "start GC")
}

func Test_GCHistory_ListsRuns(t *testing.T) {
	loginAndReload(t)
	startDryRunGC(t)

	var latest []gcRun
	doJSON(t, http.MethodGet, gcPath+"?page=1&page_size=1&sort=-creation_time", nil, &latest)
	require.Len(t, latest, 1)

	out, err := captureStdout(t, func() error {
		return harbor(t, "gc", "history", "--output-format", "json")
	})
	require.NoError(t, err)

	var runs []gcRun
	require.NoError(t, json.Unmarshal([]byte(out), &runs), "output: %s", out)
	ids := make([]int64, 0, len(runs))
	for _, run := range runs {
		ids = append(ids, run.ID)
	}
	assert.Contains(t, ids, latest[0].ID)

	out, err = captureStdout(t, func() error {
		return harbor(t, "gc", "history", "--page-size", "1", "--output-format", "json")
	})
	require.NoError(t, err)

	runs = nil
	require.NoError(t, json.Unmarshal([]byte(out), &runs), "output: %s", out)
	assert.Len(t, runs, 1)
}

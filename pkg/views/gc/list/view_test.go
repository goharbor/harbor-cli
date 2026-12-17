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
package list

import (
	"testing"
	"time"

	"github.com/go-openapi/strfmt"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHistoryRows(t *testing.T) {
	now := strfmt.DateTime(time.Now().Add(-2 * time.Hour))

	t.Run("run with parameters", func(t *testing.T) {
		rows, err := historyRows([]*models.GCHistory{{
			ID:            5,
			JobKind:       "MANUAL",
			JobStatus:     "Success",
			JobParameters: `{"delete_tag":false,"delete_untagged":true,"dry_run":true,"time_window":2,"workers":2}`,
			CreationTime:  now,
			UpdateTime:    now,
		}})
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.Equal(t, []string{"5", "MANUAL", "Success", "True", "True", "2", "2 hours ago", "2 hours ago"}, []string(rows[0]))
	})

	t.Run("missing fields show placeholders", func(t *testing.T) {
		rows, err := historyRows([]*models.GCHistory{{ID: 6, CreationTime: now, UpdateTime: now}})
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.Equal(t, []string{"6", placeholder, placeholder, placeholder, placeholder, placeholder}, []string(rows[0][:6]))
	})

	t.Run("nil runs are skipped", func(t *testing.T) {
		rows, err := historyRows([]*models.GCHistory{nil, {ID: 7, CreationTime: now, UpdateTime: now}})
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.Equal(t, "7", rows[0][0])
	})
}

func TestParseParameters(t *testing.T) {
	yes, no, workers := true, false, 3

	tests := []struct {
		name string
		raw  string
		want gcParameters
	}{
		{name: "all fields", raw: `{"dry_run":false,"delete_untagged":true,"workers":3}`, want: gcParameters{DryRun: &no, DeleteUntagged: &yes, Workers: &workers}},
		{name: "some fields", raw: `{"dry_run":true}`, want: gcParameters{DryRun: &yes}},
		{name: "empty", raw: "", want: gcParameters{}},
		{name: "malformed", raw: `{"dry_run":`, want: gcParameters{}},
		{name: "wrong type keeps the other fields", raw: `{"dry_run":"yes","workers":3}`, want: gcParameters{Workers: &workers}},
		{name: "null value", raw: `{"dry_run":null,"delete_untagged":true}`, want: gcParameters{DeleteUntagged: &yes}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, parseParameters(tt.raw))
		})
	}
}

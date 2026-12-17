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
package gc

import (
	"errors"
	"testing"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHistoryCommand_InvalidPagination(t *testing.T) {
	tests := []struct {
		name  string
		flags []string
	}{
		{name: "page below 1", flags: []string{"--page", "0"}},
		{name: "negative page size", flags: []string{"--page-size", "-1"}},
		{name: "page size too large", flags: []string{"--page-size", "101"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Error(t, testutil.TestCmd(t, HistoryCommand, tt.flags...))
		})
	}
}

// stubListGCHistory serves runs in pages and records the pages requested.
func stubListGCHistory(t *testing.T, total int) *[]api.ListFlags {
	t.Helper()

	original := listGCHistory
	t.Cleanup(func() { listGCHistory = original })

	var calls []api.ListFlags
	listGCHistory = func(opts api.ListFlags) ([]*models.GCHistory, error) {
		calls = append(calls, opts)
		start := int((opts.Page - 1) * opts.PageSize)
		var page []*models.GCHistory
		for i := start; i < total && i < start+int(opts.PageSize); i++ {
			page = append(page, &models.GCHistory{ID: int64(i + 1)})
		}
		return page, nil
	}
	return &calls
}

func TestFetchGCHistory_AllPages(t *testing.T) {
	calls := stubListGCHistory(t, 230)

	history, err := fetchGCHistory(api.ListFlags{Page: 4, PageSize: 0})
	require.NoError(t, err)

	assert.Len(t, history, 230)
	require.Len(t, *calls, 3)
	for i, call := range *calls {
		assert.Equal(t, int64(i+1), call.Page)
		assert.Equal(t, int64(100), call.PageSize)
	}
}

func TestFetchGCHistory_SinglePage(t *testing.T) {
	calls := stubListGCHistory(t, 230)

	history, err := fetchGCHistory(api.ListFlags{Page: 2, PageSize: 10, Sort: "-creation_time"})
	require.NoError(t, err)

	assert.Len(t, history, 10)
	assert.Equal(t, int64(11), history[0].ID)
	require.Len(t, *calls, 1)
	assert.Equal(t, "-creation_time", (*calls)[0].Sort)
}

func TestFetchGCHistory_ReturnsError(t *testing.T) {
	original := listGCHistory
	t.Cleanup(func() { listGCHistory = original })
	listGCHistory = func(api.ListFlags) ([]*models.GCHistory, error) {
		return nil, errors.New("forbidden")
	}

	_, err := fetchGCHistory(api.ListFlags{Page: 1, PageSize: 0})
	assert.EqualError(t, err, "forbidden")
}

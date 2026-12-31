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
package immutable

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/goharbor/go-client/pkg/harbor"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func runUpdate(t *testing.T, handler http.HandlerFunc, args ...string) error {
	t.Helper()
	server := httptest.NewServer(handler)
	defer server.Close()
	utils.ClientOnce = sync.Once{}
	utils.ClientOnce.Do(func() {
		utils.ClientInstance = utils.GetClientByConfig(&harbor.ClientSetConfig{URL: server.URL})
		utils.ClientErr = nil
	})
	defer func() {
		utils.ClientOnce = sync.Once{}
		utils.ClientInstance = nil
		utils.ClientErr = nil
	}()
	cmd := Immutable()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(append([]string{"update", "2024"}, args...))
	return cmd.Execute()
}

func TestUpdateImmutablePreservesSelectors(t *testing.T) {
	rule := models.ImmutableRule{
		ID: 7, Disabled: true, Action: "immutable", Priority: 3,
		TagSelectors: []*models.ImmutableSelector{
			{Kind: "doublestar", Pattern: "v*", Decoration: "matches", Extras: "keep"},
			{Pattern: "stable", Decoration: "excludes"},
		},
		ScopeSelectors: map[string][]models.ImmutableSelector{
			"repository": {{Pattern: "app", Decoration: "repoMatches"}, {Pattern: "test", Decoration: "repoExcludes"}},
			"other":      {{Pattern: "keep"}},
		},
	}
	var gets, puts atomic.Int32
	err := runUpdate(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.Header.Get("X-Is-Resource-Name"))
		w.Header().Set("Content-Type", "application/json")
		const path = "/api/v2.0/projects/2024/immutabletagrules"
		switch r.Method {
		case http.MethodGet:
			gets.Add(1)
			assert.Equal(t, path, r.URL.Path)
			other := rule
			other.ID = 1
			assert.NoError(t, json.NewEncoder(w).Encode([]models.ImmutableRule{other, rule}))
		case http.MethodPut:
			puts.Add(1)
			assert.Equal(t, path+"/7", r.URL.Path)
			var got models.ImmutableRule
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&got))
			want := rule
			want.TagSelectors = []*models.ImmutableSelector{
				{Kind: "doublestar", Pattern: "release-*", Decoration: "matches", Extras: "keep"},
				rule.TagSelectors[1],
			}
			assert.Equal(t, want, got)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	}, "--id", "7", "--tag-pattern", "release-*")
	require.NoError(t, err)
	assert.EqualValues(t, 1, gets.Load())
	assert.EqualValues(t, 1, puts.Load())
}

func TestUpdateImmutableErrors(t *testing.T) {
	for _, tc := range []struct {
		name, body, want string
		status           int
	}{
		{"list failure", "{}", "failed to list immutable rules", 500},
		{"empty project", "[]", "no immutable tag rules", 200},
		{"unknown ID", `[{"id":9}]`, "rule 7 not found", 200},
		{"missing selector", `[{"id":7}]`, "no tag selector", 200},
		{"update failure", `[{"id":7,"tag_selectors":[{"pattern":"old"}]}]`, "failed to update immutable rule", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := runUpdate(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodPut {
					assert.Equal(t, "update failure", tc.name)
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = io.WriteString(w, "{}")
					return
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}, "--id", "7", "--tag-pattern", "new")
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestEditRuleWithoutRepository(t *testing.T) {
	rule := &models.ImmutableRule{ID: 7, TagSelectors: []*models.ImmutableSelector{{Pattern: "v*"}}}
	err := runUpdate(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			assert.NoError(t, json.NewEncoder(w).Encode([]*models.ImmutableRule{rule}))
			return
		}
		var got models.ImmutableRule
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&got))
		assert.Empty(t, got.ScopeSelectors)
		assert.Equal(t, "stable", got.TagSelectors[0].Pattern)
	}, "--id", "7", "--tag-pattern", "stable")
	require.NoError(t, err)
}

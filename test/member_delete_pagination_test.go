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
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	v2client "github.com/goharbor/go-client/pkg/sdk/v2.0/client"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/cmd/harbor/root/project/member"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memberPaginationTransport func(*http.Request) (*http.Response, error)

func (f memberPaginationTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestMemberDeleteAllPagination(t *testing.T) {
	for _, project := range []string{"demo", "42"} {
		for _, tc := range []struct {
			name                        string
			total, failPage, failDelete int
		}{
			{name: "empty"},
			{name: "one member", total: 1},
			{name: "more than default page", total: 11},
			{name: "full page", total: 100},
			{name: "second page", total: 101},
			{name: "two full pages", total: 200},
			{name: "third page", total: 201},
			{name: "first page error", total: 201, failPage: 1},
			{name: "later page error", total: 201, failPage: 2},
			{name: "deletion error", total: 101, failDelete: 1},
		} {
			t.Run(project+"/"+tc.name, func(t *testing.T) {
				var mu sync.Mutex
				remaining := make(map[int]bool, tc.total)
				for id := 1; id <= tc.total; id++ {
					remaining[id] = true
				}
				var pages []int
				var deleted []int
				listedAll := false
				earlyDeletion := false
				projectPath := "/api/v2.0/projects/" + project
				transport := memberPaginationTransport(func(r *http.Request) (*http.Response, error) {
					mu.Lock()
					defer mu.Unlock()
					assert.Equal(t, "true", r.Header.Get("X-Is-Resource-Name"))
					status, body := http.StatusOK, ""
					switch {
					case r.Method == http.MethodGet && r.URL.Path == projectPath:
						body = fmt.Sprintf(`{"project_id":42,"name":%q}`, project)
					case r.Method == http.MethodGet && r.URL.Path == projectPath+"/members":
						page, _ := strconv.Atoi(r.URL.Query().Get("page"))
						size, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
						if page < 1 {
							page = 1
						}
						if size < 1 {
							size = 10
						}
						pages = append(pages, page)
						assert.Equal(t, 100, size, "request a bounded maximum-size page")
						if page == tc.failPage {
							status, body = http.StatusForbidden, `{"errors":[{"code":"FORBIDDEN","message":"member list denied"}]}`
							break
						}
						// Use the remaining dataset so deleting between pages shifts the results.
						var ids []int
						for id := 1; id <= tc.total; id++ {
							if remaining[id] {
								ids = append(ids, id)
							}
						}
						start := min((page-1)*size, len(ids))
						end := min(start+size, len(ids))
						rows := []*models.ProjectMemberEntity{}
						for _, id := range ids[start:end] {
							rows = append(rows, &models.ProjectMemberEntity{ID: int64(id), EntityID: int64(id + 1000), EntityName: fmt.Sprintf("user%d", id)})
						}
						listedAll = len(rows) < size
						raw, err := json.Marshal(rows)
						require.NoError(t, err)
						body = string(raw)
					case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, projectPath+"/members/"):
						if !listedAll {
							earlyDeletion = true
						}
						id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, projectPath+"/members/"))
						assert.NoError(t, err)
						assert.True(t, remaining[id], "delete an existing membership exactly once")
						deleted = append(deleted, id)
						if id == tc.failDelete {
							status, body = http.StatusForbidden, `{"errors":[{"code":"FORBIDDEN","message":"member deletion denied"}]}`
						} else {
							delete(remaining, id)
						}
					default:
						t.Errorf("unexpected request: %s %s", r.Method, r.URL)
						status, body = http.StatusNotFound, `{"errors":[{"code":"NOT_FOUND","message":"unexpected request"}]}`
					}
					return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
				})
				utils.ClientOnce = sync.Once{}
				utils.ClientOnce.Do(func() {})
				utils.ClientInstance = v2client.New(v2client.Config{Transport: transport})
				utils.ClientErr = nil
				t.Cleanup(func() {
					utils.ClientOnce = sync.Once{}
					utils.ClientInstance = nil
					utils.ClientErr = nil
				})
				cmd := member.DeleteMemberCommand()
				cmd.SetArgs([]string{project, "--all"})
				cmd.SilenceUsage = true
				cmd.SilenceErrors = true
				err := cmd.Execute()
				switch {
				case tc.failPage != 0:
					require.ErrorContains(t, err, "listProjectMembersForbidden")
					assert.Empty(t, deleted, "a failed list must prevent all deletions")
					assert.Len(t, remaining, tc.total)
				case tc.failDelete != 0:
					require.ErrorContains(t, err, "failed to delete 1 member(s)")
					assert.Equal(t, map[int]bool{tc.failDelete: true}, remaining)
					assert.Len(t, deleted, tc.total)
				case tc.total == 0:
					require.ErrorContains(t, err, "no members found in project")
					assert.Empty(t, deleted)
				default:
					require.NoError(t, err)
					assert.Empty(t, remaining)
					assert.Len(t, deleted, tc.total)
				}
				assert.False(t, earlyDeletion, "collect every page before starting deletion")
				pageCount := tc.total/100 + 1
				if tc.failPage != 0 {
					pageCount = tc.failPage
				}
				wantPages := make([]int, pageCount)
				for i := range wantPages {
					wantPages[i] = i + 1
				}
				assert.Equal(t, wantPages, pages)
			})
		}
	}
}

func TestMemberDeleteAllLimitsConcurrentRequests(t *testing.T) {
	for _, failDeletes := range []bool{false, true} {
		t.Run(fmt.Sprintf("deletion errors=%t", failDeletes), func(t *testing.T) {
			const total, limit = 201, 5
			var mu sync.Mutex
			active, peak := 0, 0
			attempts := make(map[int]int)
			started := make(chan struct{}, total)
			release := make(chan struct{})
			var releaseOnce sync.Once
			transport := memberPaginationTransport(func(r *http.Request) (*http.Response, error) {
				status, body := http.StatusOK, ""
				if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/members") {
					page, _ := strconv.Atoi(r.URL.Query().Get("page"))
					size, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
					if page < 1 {
						page = 1
					}
					if size < 1 {
						size = 10
					}
					rows := []*models.ProjectMemberEntity{}
					for id := (page-1)*size + 1; id <= min(page*size, total); id++ {
						rows = append(rows, &models.ProjectMemberEntity{ID: int64(id)})
					}
					raw, err := json.Marshal(rows)
					if err != nil {
						return nil, err
					}
					body = string(raw)
				} else if r.Method == http.MethodDelete {
					id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/api/v2.0/projects/demo/members/"))
					if err != nil {
						return nil, err
					}
					mu.Lock()
					attempts[id]++
					active++
					peak = max(peak, active)
					mu.Unlock()
					started <- struct{}{}
					<-release
					mu.Lock()
					active--
					mu.Unlock()
					if failDeletes && (id == 3 || id == 7) {
						status, body = http.StatusForbidden, `{"errors":[{"code":"FORBIDDEN","message":"member deletion denied"}]}`
					}
				} else {
					body = `{"project_id":42,"name":"demo"}`
				}
				return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
			})
			utils.ClientOnce = sync.Once{}
			utils.ClientOnce.Do(func() {})
			utils.ClientInstance = v2client.New(v2client.Config{Transport: transport})
			utils.ClientErr = nil
			result := make(chan error, 1)
			finished := make(chan struct{})
			cmd := member.DeleteMemberCommand()
			cmd.SetArgs([]string{"demo", "--all"})
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true
			go func() { result <- cmd.Execute(); close(finished) }()
			t.Cleanup(func() {
				releaseOnce.Do(func() { close(release) })
				<-finished
				utils.ClientOnce = sync.Once{}
				utils.ClientInstance = nil
				utils.ClientErr = nil
			})
			deadline := time.After(5 * time.Second)
			for range limit {
				select {
				case <-started:
				case <-deadline:
					t.Fatal("timed out waiting for deletion workers")
				}
			}
			// Hold the first requests open to expose any additional workers.
			select {
			case <-started:
				t.Error("more than five delete requests started concurrently")
			case <-time.After(100 * time.Millisecond):
			}
			releaseOnce.Do(func() { close(release) })
			select {
			case err := <-result:
				if failDeletes {
					require.ErrorContains(t, err, "failed to delete 2 member(s)")
				} else {
					require.NoError(t, err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("bulk deletion did not finish")
			}
			<-finished
			assert.LessOrEqual(t, peak, limit)
			assert.Len(t, attempts, total, "attempt every member even after deletion errors")
			for id := 1; id <= total; id++ {
				assert.Equal(t, 1, attempts[id], "membership %d", id)
			}
		})
	}
}

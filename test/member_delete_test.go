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
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	v2client "github.com/goharbor/go-client/pkg/sdk/v2.0/client"
	"github.com/goharbor/harbor-cli/cmd/harbor/root/project/member"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type memberDeleteTransport func(*http.Request) (*http.Response, error)

func (f memberDeleteTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestMemberDeleteProjectLookupMode(t *testing.T) {
	for _, project := range []struct {
		name, argument, resourceName string
		byID                         bool
	}{
		{name: "project name", argument: "demo", resourceName: "true"},
		{name: "project ID", argument: "42", resourceName: "false", byID: true},
		{name: "numeric project name", argument: "42", resourceName: "true"},
	} {
		for _, all := range []bool{false, true} {
			mode := "username"
			if all {
				mode = "all"
			}
			for _, failure := range []string{"", "lookup", "delete"} {
				outcome := failure
				if outcome == "" {
					outcome = "success"
				}
				t.Run(project.name+"/"+mode+"/"+outcome, func(t *testing.T) {
					var requests []string
					projectPath := "/api/v2.0/projects/" + project.argument
					transport := memberDeleteTransport(func(r *http.Request) (*http.Response, error) {
						header := r.Header.Get("X-Is-Resource-Name")
						requests = append(requests, r.Method+" "+r.URL.Path+" resource-name="+header)
						status, body := http.StatusOK, ""
						switch {
						case header != project.resourceName:
							status, body = http.StatusNotFound, `{"errors":[{"code":"NOT_FOUND","message":"wrong project lookup mode"}]}`
						case r.Method == http.MethodGet && r.URL.Path == projectPath:
							body = `{"project_id":42,"name":"demo"}`
						case r.Method == http.MethodGet && r.URL.Path == projectPath+"/members":
							if all {
								assert.Empty(t, r.URL.Query().Get("entityname"))
							} else {
								assert.Equal(t, "alice", r.URL.Query().Get("entityname"))
							}
							if failure == "lookup" {
								status, body = http.StatusForbidden, `{"errors":[{"code":"FORBIDDEN","message":"lookup denied"}]}`
							} else {
								// Membership IDs differ from user IDs.
								body = `[{"id":9,"entity_id":3,"entity_name":"alice","entity_type":"u","role_id":2}]`
							}
						case r.Method == http.MethodDelete && r.URL.Path == projectPath+"/members/9":
							if failure == "delete" {
								status, body = http.StatusForbidden, `{"errors":[{"code":"FORBIDDEN","message":"deletion denied"}]}`
							}
						default:
							t.Errorf("unexpected request: %s %s", r.Method, r.URL)
							status, body = http.StatusNotFound, `{"errors":[{"code":"NOT_FOUND","message":"unexpected request"}]}`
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
					t.Cleanup(func() {
						utils.ClientOnce = sync.Once{}
						utils.ClientInstance = nil
						utils.ClientErr = nil
					})

					args := []string{project.argument}
					if project.byID {
						args = append(args, "--id")
					}
					if all {
						args = append(args, "--all")
					} else {
						args = append(args, "--username", "alice")
					}
					cmd := member.DeleteMemberCommand()
					cmd.SetArgs(args)
					cmd.SilenceUsage = true
					cmd.SilenceErrors = true
					err := cmd.Execute()
					switch failure {
					case "lookup":
						require.ErrorContains(t, err, "listProjectMembersForbidden")
					case "delete":
						require.ErrorContains(t, err, "deleteProjectMemberForbidden")
					default:
						require.NoError(t, err)
					}
					want := []string{
						"GET " + projectPath + " resource-name=" + project.resourceName,
						"GET " + projectPath + "/members resource-name=" + project.resourceName,
					}
					if failure != "lookup" {
						want = append(want, "DELETE "+projectPath+"/members/9 resource-name="+project.resourceName)
					}
					assert.Equal(t, want, requests)
				})
			}
		}
	}
}

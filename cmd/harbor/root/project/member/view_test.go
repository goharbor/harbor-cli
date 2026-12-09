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

package member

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

type recordedMemberReq struct {
	Path            string
	XIsResourceName string
}

func useFakeMemberServer(t *testing.T, status int, payload *models.ProjectMemberEntity) func() recordedMemberReq {
	t.Helper()

	var mu sync.Mutex
	var got recordedMemberReq
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = recordedMemberReq{
			Path:            r.URL.Path,
			XIsResourceName: r.Header.Get("X-Is-Resource-Name"),
		}
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if payload != nil {
			_ = json.NewEncoder(w).Encode(payload)
		}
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

	return func() recordedMemberReq {
		mu.Lock()
		defer mu.Unlock()
		return got
	}
}

func setOutputFormat(t *testing.T, format string) {
	t.Helper()
	prev := viper.GetString("output-format")
	viper.Set("output-format", format)
	t.Cleanup(func() {
		viper.Set("output-format", prev)
	})
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	defer func() {
		os.Stdout = orig
	}()

	fn()

	require.NoError(t, w.Close())
	var buf bytes.Buffer
	_, err = io.Copy(&buf, r)
	require.NoError(t, err)
	require.NoError(t, r.Close())
	return buf.String()
}

func runViewMember(args ...string) error {
	cmd := ViewMemberCommand()
	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	return cmd.Execute()
}

func TestViewMemberCommand_JSONAndYAML(t *testing.T) {
	entity := &models.ProjectMemberEntity{
		ID:         5,
		ProjectID:  3,
		EntityName: "alice",
		EntityType: "u",
		RoleID:     2,
		RoleName:   "developer",
	}

	t.Run("outputs json by project name", func(t *testing.T) {
		gotReq := useFakeMemberServer(t, http.StatusOK, entity)
		setOutputFormat(t, "json")

		var err error
		out := captureStdout(t, func() {
			err = runViewMember("my-project", "5")
		})

		require.NoError(t, err)
		req := gotReq()
		assert.Equal(t, "/api/v2.0/projects/my-project/members/5", req.Path)
		assert.Equal(t, "true", req.XIsResourceName)

		var decoded models.ProjectMemberEntity
		require.NoError(t, json.Unmarshal([]byte(out), &decoded))
		assert.Equal(t, int64(5), decoded.ID)
		assert.Equal(t, "alice", decoded.EntityName)
		assert.Equal(t, "developer", decoded.RoleName)
	})

	t.Run("outputs yaml by project id", func(t *testing.T) {
		gotReq := useFakeMemberServer(t, http.StatusOK, entity)
		setOutputFormat(t, "yaml")

		var err error
		out := captureStdout(t, func() {
			err = runViewMember("--id", "3", "5")
		})

		require.NoError(t, err)
		req := gotReq()
		assert.Equal(t, "/api/v2.0/projects/3/members/5", req.Path)
		assert.Equal(t, "false", req.XIsResourceName)
		assert.Contains(t, out, "entityname: alice")
	})
}

func TestViewMemberCommand_Errors(t *testing.T) {
	t.Run("rejects invalid member ID", func(t *testing.T) {
		for _, args := range [][]string{
			{"my-project", "abc"},
			{"my-project", "0"},
			{"--", "my-project", "-1"},
		} {
			err := runViewMember(args...)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "invalid member ID")
		}
	})

	t.Run("returns not found on 404", func(t *testing.T) {
		useFakeMemberServer(t, http.StatusNotFound, nil)

		err := runViewMember("my-project", "99")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "member 99 not found in project my-project")
	})

	t.Run("rejects unsupported output format", func(t *testing.T) {
		useFakeMemberServer(t, http.StatusOK, &models.ProjectMemberEntity{ID: 5, EntityName: "alice"})
		setOutputFormat(t, "xml")

		err := runViewMember("my-project", "5")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unable to output in the specified 'xml' format")
	})
}

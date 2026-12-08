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
package registry

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/goharbor/go-client/pkg/harbor"
	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// useFakeAdaptersServer points the shared Harbor client at a fake server that
// answers the registry provider list (GET /replication/adapters) with the given
// status and body. It returns a counter of registry create requests
// (POST /registries), which must stay at zero when the provider list fails.
func useFakeAdaptersServer(t *testing.T, status int, body string) *atomic.Int32 {
	t.Helper()

	var creates atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v2.0/replication/adapters":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v2.0/registries":
			creates.Add(1)
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusNotFound)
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
	return &creates
}

func TestCreateRegistryViewReturnsProviderListError(t *testing.T) {
	creates := useFakeAdaptersServer(t, http.StatusInternalServerError,
		`{"errors":[{"code":"UNKNOWN","message":"adapters unavailable"}]}`)

	err := createRegistryView(&api.CreateRegView{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get registry providers")
	assert.Zero(t, creates.Load(), "no registry may be created when providers cannot be listed")
}

func TestCreateRegistryViewRejectsEmptyProviderList(t *testing.T) {
	creates := useFakeAdaptersServer(t, http.StatusOK, `[]`)

	err := createRegistryView(&api.CreateRegView{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "no registry providers available")
	assert.Zero(t, creates.Load(), "no registry may be created without a provider")
}

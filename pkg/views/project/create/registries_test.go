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
package create

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/goharbor/go-client/pkg/harbor"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pagedRegistryServer serves total registries the way Harbor does: page_size
// defaults to 10 and page to 1.
func pagedRegistryServer(t *testing.T, total int) *httptest.Server {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, pageSize := 1, 10
		if v := r.URL.Query().Get("page"); v != "" {
			page, _ = strconv.Atoi(v)
		}
		if v := r.URL.Query().Get("page_size"); v != "" {
			pageSize, _ = strconv.Atoi(v)
		}
		// Harbor rejects a page size above its limit.
		if int64(pageSize) > utils.MaxPageSize {
			http.Error(w, `{"errors":[{"code":"UNPROCESSABLE_ENTITY","message":"page_size is too large"}]}`, http.StatusUnprocessableEntity)
			return
		}

		registries := []*models.Registry{}
		for i := (page - 1) * pageSize; i < total && i < page*pageSize; i++ {
			registries = append(registries, &models.Registry{ID: int64(i + 1), Name: "registry-" + strconv.Itoa(i+1)})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(registries)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestListAllRegistriesReadsAllPages(t *testing.T) {
	for _, total := range []int{0, 3, 10, 100, 250} {
		t.Run(strconv.Itoa(total), func(t *testing.T) {
			srv := pagedRegistryServer(t, total)
			client := utils.GetClientByConfig(&harbor.ClientSetConfig{URL: srv.URL})

			resp, err := listAllRegistries(context.Background(), client)
			require.NoError(t, err)
			require.Len(t, resp.Payload, total)
			for i, reg := range resp.Payload {
				assert.Equal(t, int64(i+1), reg.ID)
			}
		})
	}
}

func TestListAllRegistriesReturnsServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"errors":[{"code":"UNAUTHORIZED","message":"unauthorized"}]}`, http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	client := utils.GetClientByConfig(&harbor.ClientSetConfig{URL: srv.URL})

	_, err := listAllRegistries(context.Background(), client)
	require.Error(t, err)
}

func TestProxyCacheValidator(t *testing.T) {
	failed := proxyCacheValidator(errors.New("page 2 failed"))
	if err := failed(false); err != nil {
		t.Errorf("regular project must not be blocked, got %v", err)
	}
	if err := failed(true); err == nil {
		t.Error("proxy cache project must be blocked when registries cannot be listed")
	}
	if err := proxyCacheValidator(nil)(true); err != nil {
		t.Errorf("proxy cache must be allowed when the listing worked, got %v", err)
	}
}

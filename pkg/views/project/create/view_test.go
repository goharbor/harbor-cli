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
	"errors"
	"testing"

	"github.com/charmbracelet/huh"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/registry"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadRegistrySelectOptions(t *testing.T) {
	t.Run("returns options when registries are loaded", func(t *testing.T) {
		fetch := func() (*registry.ListRegistriesOK, error) {
			return &registry.ListRegistriesOK{
				Payload: []*models.Registry{
					{ID: 1, Name: "dockerhub", URL: "https://hub.docker.com"},
					{ID: 2, Name: "ghcr", URL: "https://ghcr.io"},
				},
			}, nil
		}

		opts, err := loadRegistrySelectOptions(fetch)
		require.NoError(t, err)
		require.Len(t, opts, 2)
		assert.Equal(t, huh.NewOption("dockerhub (https://hub.docker.com)", "1"), opts[0])
		assert.Equal(t, huh.NewOption("ghcr (https://ghcr.io)", "2"), opts[1])
	})

	t.Run("returns empty options and preserves error on fetch failure", func(t *testing.T) {
		fetchErr := errors.New("forbidden")
		fetch := func() (*registry.ListRegistriesOK, error) {
			return nil, fetchErr
		}

		opts, err := loadRegistrySelectOptions(fetch)
		require.ErrorIs(t, err, fetchErr)
		assert.Empty(t, opts)
	})

	t.Run("handles nil response without panicking", func(t *testing.T) {
		fetch := func() (*registry.ListRegistriesOK, error) {
			return nil, nil
		}

		opts, err := loadRegistrySelectOptions(fetch)
		require.NoError(t, err)
		assert.Empty(t, opts)
	})

	t.Run("skips nil entries in payload", func(t *testing.T) {
		fetch := func() (*registry.ListRegistriesOK, error) {
			return &registry.ListRegistriesOK{
				Payload: []*models.Registry{
					nil,
					{ID: 3, Name: "quay", URL: "https://quay.io"},
				},
			}, nil
		}

		opts, err := loadRegistrySelectOptions(fetch)
		require.NoError(t, err)
		require.Len(t, opts, 1)
		assert.Equal(t, huh.NewOption("quay (https://quay.io)", "3"), opts[0])
	})
}

func TestValidateProxyCacheSelection(t *testing.T) {
	t.Run("allows non-proxy-cache project when registry fetch failed", func(t *testing.T) {
		view := &CreateView{
			ProjectName:  "my-project",
			StorageLimit: "-1",
			ProxyCache:   false,
		}

		err := validateProxyCacheSelection(view, errors.New("forbidden"))
		assert.NoError(t, err)
	})

	t.Run("returns fetch error when proxy cache is enabled without registries", func(t *testing.T) {
		fetchErr := errors.New("forbidden")
		view := &CreateView{
			ProjectName:  "my-proxy",
			StorageLimit: "-1",
			ProxyCache:   true,
		}

		err := validateProxyCacheSelection(view, fetchErr)
		require.ErrorIs(t, err, fetchErr)
	})

	t.Run("returns error when proxy cache is enabled and no registries exist", func(t *testing.T) {
		view := &CreateView{
			ProjectName:  "my-proxy",
			StorageLimit: "-1",
			ProxyCache:   true,
		}

		err := validateProxyCacheSelection(view, nil)
		require.Error(t, err)
	})

	t.Run("allows proxy cache when registry ID is selected", func(t *testing.T) {
		view := &CreateView{
			ProjectName:  "my-proxy",
			StorageLimit: "-1",
			ProxyCache:   true,
			RegistryID:   "1",
		}

		err := validateProxyCacheSelection(view, nil)
		assert.NoError(t, err)
	})

	t.Run("rejects zero registry ID when proxy cache is enabled", func(t *testing.T) {
		view := &CreateView{
			ProjectName:  "my-proxy",
			StorageLimit: "-1",
			ProxyCache:   true,
			RegistryID:   "0",
		}

		err := validateProxyCacheSelection(view, nil)
		require.Error(t, err)
	})

	t.Run("rejects negative registry ID when proxy cache is enabled", func(t *testing.T) {
		view := &CreateView{
			ProjectName:  "my-proxy",
			StorageLimit: "-1",
			ProxyCache:   true,
			RegistryID:   "-1",
		}

		err := validateProxyCacheSelection(view, nil)
		require.Error(t, err)
	})

	t.Run("rejects malformed registry ID when proxy cache is enabled", func(t *testing.T) {
		view := &CreateView{
			ProjectName:  "my-proxy",
			StorageLimit: "-1",
			ProxyCache:   true,
			RegistryID:   "abc",
		}

		err := validateProxyCacheSelection(view, nil)
		require.Error(t, err)
	})

	t.Run("rejects nil view", func(t *testing.T) {
		err := validateProxyCacheSelection(nil, nil)
		require.Error(t, err)
	})
}

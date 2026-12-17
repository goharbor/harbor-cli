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

	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/stretchr/testify/require"
)

// TestCreateRegistryViewReturnsProviderError verifies that a failure to fetch
// the registry provider types is returned to the caller instead of opening a
// form with an empty provider list.
func TestCreateRegistryViewReturnsProviderError(t *testing.T) {
	want := errors.New("no Harbor credentials found")

	orig := getRegistryProviders
	getRegistryProviders = func() ([]string, error) { return nil, want }
	t.Cleanup(func() { getRegistryProviders = orig })

	err := CreateRegistryView(&api.CreateRegView{})
	require.ErrorIs(t, err, want)
}

// TestCreateRegistryViewReturnsEmptyProvidersError verifies that an empty
// provider list without an API error returns an error instead of opening an
// empty huh select field.
func TestCreateRegistryViewReturnsEmptyProvidersError(t *testing.T) {
	orig := getRegistryProviders
	getRegistryProviders = func() ([]string, error) { return []string{}, nil }
	t.Cleanup(func() { getRegistryProviders = orig })

	err := CreateRegistryView(&api.CreateRegView{})
	require.ErrorContains(t, err, "no registry providers")
}

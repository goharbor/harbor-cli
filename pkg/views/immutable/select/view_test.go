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
	"testing"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/stretchr/testify/assert"
)

func TestScopeLabels(t *testing.T) {
	scopes := map[string][]models.ImmutableSelector{
		"repository": {
			{Decoration: "repoMatches", Pattern: "app*"},
			{Decoration: "repoExcludes", Pattern: "test"},
		},
		"other": {{Decoration: "matches", Pattern: "legacy"}},
	}
	assert.Equal(t, "other [matches legacy], repositories [repoMatches app*, repoExcludes test]", scopeLabels(scopes))
	delete(scopes, "repository")
	assert.Equal(t, "other [matches legacy]", scopeLabels(scopes))
	assert.Empty(t, scopeLabels(nil))
}

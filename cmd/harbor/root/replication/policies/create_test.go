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
package policies

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	config "github.com/goharbor/harbor-cli/pkg/config/replication"
	"github.com/stretchr/testify/require"
)

func TestConvertToPolicyKeepsAllTagFilters(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "release.yaml")
	content := `name: release-pair
replication_mode: push
target_registry: local-mirror
trigger_mode: manual
enabled: true
replication_filter:
  - {type: tag, decoration: matches, value: "v*"}
  - {type: tag, decoration: excludes, value: "*-rc*"}
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	view, err := config.LoadConfigFromFile(path)
	require.NoError(t, err)

	policy := ConvertToPolicy(view, &models.Registry{ID: 1})

	var got []string
	for _, f := range policy.Filters {
		got = append(got, f.Type+":"+f.Decoration+":"+f.Value.(string))
	}
	require.Equal(t, []string{"tag:matches:v*", "tag:excludes:*-rc*"}, got)
}

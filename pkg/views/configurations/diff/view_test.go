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
package view

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func diffOutput(t *testing.T, upstream, local map[string]any) string {
	t.Helper()

	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	require.NoError(t, err)
	stdout := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = stdout }()

	DiffConfigurations(upstream, local)
	require.NoError(t, out.Close())

	printed, err := os.ReadFile(out.Name())
	require.NoError(t, err)
	return string(printed)
}

func TestDiffConfigurationsShowsOnlyLocalFields(t *testing.T) {
	upstream := map[string]any{"SelfRegistration": true, "SessionTimeout": int64(60)}

	output := diffOutput(t, upstream, map[string]any{"SelfRegistration": false, "BannerMessage": ""})

	assert.Contains(t, output, "1 to add")
	assert.Contains(t, output, "BannerMessage")
	assert.Contains(t, output, "1 to modify")
	assert.Contains(t, output, "SelfRegistration")
	assert.NotContains(t, output, "to remove")
	assert.NotContains(t, output, "SessionTimeout")
}

func TestDiffConfigurationsNoChanges(t *testing.T) {
	upstream := map[string]any{"SelfRegistration": false, "SessionTimeout": int64(60)}

	output := diffOutput(t, upstream, map[string]any{"SelfRegistration": false})

	assert.Contains(t, output, "No changes detected")
}

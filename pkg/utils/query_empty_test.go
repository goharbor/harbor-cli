// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package utils_test

import (
	"testing"

	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestBuildQueryParam_EmptyFuzzyKeyOrValue(t *testing.T) {
	for _, arg := range []string{"=alice", "name=", "="} {
		result, err := utils.BuildQueryParam(
			[]string{arg},
			nil,
			nil,
			[]string{"name"},
		)
		assert.Error(t, err)
		assert.Empty(t, result)
	}
}

func TestBuildQueryParam_EmptyMatchKeyOrValue(t *testing.T) {
	for _, arg := range []string{"=alice", "name=", "="} {
		result, err := utils.BuildQueryParam(
			nil,
			[]string{arg},
			nil,
			[]string{"name"},
		)
		assert.Error(t, err)
		assert.Empty(t, result)
	}
}

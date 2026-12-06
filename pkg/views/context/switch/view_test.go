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

package list

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/goharbor/harbor-cli/pkg/views/base/selection"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContextListEmpty(t *testing.T) {
	got, err := ContextList(nil, "")
	require.EqualError(t, err, "no contexts found")
	assert.Empty(t, got)
}

func TestSelectedContext(t *testing.T) {
	tests := map[string]struct {
		model   tea.Model
		want    string
		wantErr error
	}{
		"active context":   {model: selection.Model{Choice: "* admin@demo"}, want: "admin@demo"},
		"inactive context": {model: selection.Model{Choice: "  user@demo"}, want: "user@demo"},
		"aborted":          {model: selection.Model{Aborted: true}, wantErr: selection.ErrUserAborted},
		"empty choice":     {model: selection.Model{}, wantErr: selection.ErrNoSelection},
		"short choice":     {model: selection.Model{Choice: "x"}, want: "x"},
		"foreign type":     {model: nil, wantErr: selection.ErrNoSelection},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := selectedContext(tt.model)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				assert.Empty(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

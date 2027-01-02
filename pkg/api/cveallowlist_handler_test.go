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
package api

import (
	"testing"
	"time"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/views/cveallowlist/update"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMergeAllowlistItems(t *testing.T) {
	existing := []*models.CVEAllowlistItem{{CVEID: "CVE-2024-0001"}, {CVEID: "CVE-2024-0002"}}

	tests := []struct {
		name     string
		existing []*models.CVEAllowlistItem
		ids      string
		want     []string
	}{
		{name: "appends to existing", existing: existing, ids: "CVE-2024-0003", want: []string{"CVE-2024-0001", "CVE-2024-0002", "CVE-2024-0003"}},
		{name: "empty existing list", existing: nil, ids: "CVE-2024-0003", want: []string{"CVE-2024-0003"}},
		{name: "skips ID already in the list", existing: existing, ids: "CVE-2024-0002,CVE-2024-0003", want: []string{"CVE-2024-0001", "CVE-2024-0002", "CVE-2024-0003"}},
		{name: "skips ID repeated in the input", existing: nil, ids: "CVE-2024-0003,CVE-2024-0003", want: []string{"CVE-2024-0003"}},
		{name: "trims whitespace", existing: existing, ids: " CVE-2024-0003 , CVE-2024-0001", want: []string{"CVE-2024-0001", "CVE-2024-0002", "CVE-2024-0003"}},
		{name: "skips blank IDs", existing: nil, ids: "CVE-2024-0003,, ,", want: []string{"CVE-2024-0003"}},
		{name: "skips nil existing items", existing: []*models.CVEAllowlistItem{nil, {CVEID: "CVE-2024-0001"}}, ids: "", want: []string{"CVE-2024-0001"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mergeAllowlistItems(tt.existing, tt.ids)
			ids := make([]string, 0, len(got))
			for _, item := range got {
				ids = append(ids, item.CVEID)
			}
			assert.Equal(t, tt.want, ids)
		})
	}
}

func TestAllowlistExpiry(t *testing.T) {
	zero := int64(0)
	current := time.Date(2030, time.January, 1, 0, 0, 0, 0, time.UTC).Unix()
	leapDay := time.Date(2028, time.February, 29, 0, 0, 0, 0, time.UTC).Unix()
	newExpiry := update.UpdateView{IsExpire: true, ExpireDate: "2028-02-29"}

	tests := []struct {
		name    string
		current *int64
		opts    update.UpdateView
		want    *int64
		wantErr bool
	}{
		{name: "keeps the current expiry", current: &current, want: &current},
		{name: "stays unset", current: nil, want: nil},
		{name: "drops a stored 0", current: &zero, want: nil},
		{name: "new expiry replaces the current one", current: &current, opts: newExpiry, want: &leapDay},
		{name: "new expiry on a list without one", current: nil, opts: newExpiry, want: &leapDay},
		{name: "invalid new expiry", current: &current, opts: update.UpdateView{IsExpire: true, ExpireDate: "soon"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := allowlistExpiry(tt.current, tt.opts)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseExpireDate(t *testing.T) {
	leapDay := time.Date(2028, time.February, 29, 0, 0, 0, 0, time.UTC).Unix()

	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{name: "dash format", input: "2028-02-29", want: leapDay},
		{name: "slash format", input: "2028/02/29", want: leapDay},
		{name: "invalid day", input: "2027-02-29", wantErr: true},
		{name: "mixed separators", input: "2028-02/29", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseExpireDate(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

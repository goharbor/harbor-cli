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
	"sync"
	"testing"

	"github.com/goharbor/go-client/pkg/harbor"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"

	"github.com/goharbor/harbor-cli/pkg/utils"
)

func TestGetHarborInfoMalformedCredentials(t *testing.T) {
	tests := []struct {
		name        string
		credentials interface{}
		wantErr     string
	}{
		{
			name:        "credentials is not a list",
			credentials: "oops",
			wantErr:     "cli info: invalid type for credentials, expected []interface{}",
		},
		{
			name:        "credential entry is not a map",
			credentials: []interface{}{"oops"},
			wantErr:     "cli info: invalid credential entry, expected map",
		},
		{
			name: "credential entry is missing serveraddress",
			credentials: []interface{}{
				map[string]interface{}{"name": "test"},
			},
			wantErr: "cli info: invalid credential entry, missing serveraddress",
		},
		{
			name: "credential entry has non-string serveraddress",
			credentials: []interface{}{
				map[string]interface{}{"name": "test", "serveraddress": 123},
			},
			wantErr: "cli info: invalid credential entry, missing serveraddress",
		},
		{
			name: "credential entry is missing name",
			credentials: []interface{}{
				map[string]interface{}{"serveraddress": "https://harbor.example.com"},
			},
			wantErr: "cli info: invalid credential entry, missing name",
		},
	}

	t.Cleanup(func() {
		viper.Reset()
		utils.ClientInstance = nil
		utils.ClientOnce = sync.Once{}
		utils.ClientErr = nil
	})

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			viper.Reset()
			viper.Set("credentials", tc.credentials)

			utils.ClientInstance = utils.GetClientByConfig(&harbor.ClientSetConfig{
				URL: "https://harbor.example.com",
			})
			utils.ClientOnce = sync.Once{}
			utils.ClientOnce.Do(func() {})
			utils.ClientErr = nil

			_, err := GetHarborInfo()
			assert.EqualError(t, err, tc.wantErr)
		})
	}
}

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
package user

import (
	"strings"
	"testing"

	"github.com/goharbor/harbor-cli/pkg/views/user/create"
	"github.com/stretchr/testify/assert"
)

func TestUserCreateCmdCommentLength(t *testing.T) {
	orig := createUserAPI
	defer func() { createUserAPI = orig }()

	tests := []struct {
		name    string
		comment string
		wantErr string
	}{
		{name: "30 bytes is accepted", comment: strings.Repeat("x", 30)},
		{name: "31 bytes is rejected", comment: strings.Repeat("x", 31), wantErr: "comment must be at most 30 bytes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			createUserAPI = func(create.CreateView) error {
				calls++
				return nil
			}

			cmd := UserCreateCmd()
			cmd.SetArgs([]string{
				"--username", "alice",
				"--email", "alice@example.com",
				"--realname", "Alice",
				"--password", "Passw0rd!",
				"--comment", tt.comment,
			})
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true
			err := cmd.Execute()

			if tt.wantErr == "" {
				assert.NoError(t, err)
				assert.Equal(t, 1, calls)
				return
			}
			assert.EqualError(t, err, tt.wantErr)
			assert.Equal(t, 0, calls, "API must not be called for an invalid comment")
		})
	}
}

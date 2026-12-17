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

	"github.com/stretchr/testify/assert"
)

// A comment over the limit must fail validation before any API request, so
// the error is the validation error and not a "failed to create user" error.
func TestUserCreateCmdRejectsLongComment(t *testing.T) {
	cmd := UserCreateCmd()
	cmd.SetArgs([]string{
		"--username", "alice",
		"--email", "alice@example.com",
		"--realname", "Alice",
		"--password", "Passw0rd!",
		"--comment", strings.Repeat("x", 31),
	})
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	assert.EqualError(t, cmd.Execute(), "comment must be at most 30 bytes")
}

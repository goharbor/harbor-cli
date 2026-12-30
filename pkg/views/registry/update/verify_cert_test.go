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
package update

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/stretchr/testify/assert"
)

// answerVerifyCert replaces the interactive form with one that moves to the
// "Verify Cert" prompt, records whether it shows "yes", and presses key there.
func answerVerifyCert(t *testing.T, key tea.KeyMsg, shown *bool) {
	t.Helper()
	orig := runForm
	runForm = func(form *huh.Form) error {
		form.Init()
		for range 20 {
			if confirm, ok := form.GetFocusedField().(*huh.Confirm); ok {
				*shown = confirm.GetValue().(bool)
				form.Update(key)
				return nil
			}
			form.NextField()
		}
		return errors.New("verify cert prompt not found")
	}
	t.Cleanup(func() { runForm = orig })
}

func TestUpdateRegistryViewVerifyCert(t *testing.T) {
	yes := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}}
	no := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}}
	enter := tea.KeyMsg{Type: tea.KeyEnter}

	tests := []struct {
		name         string
		insecure     bool
		key          tea.KeyMsg
		wantShown    bool
		wantInsecure bool
	}{
		{"verified registry, keep", false, enter, true, false},
		{"verified registry, answer yes", false, yes, true, false},
		{"verified registry, answer no", false, no, true, true},
		{"insecure registry, keep", true, enter, false, true},
		{"insecure registry, answer yes", true, yes, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var shown bool
			answerVerifyCert(t, tt.key, &shown)

			reg := &models.Registry{
				Type:     "docker-hub",
				Name:     "hub",
				URL:      "https://hub.docker.com",
				Insecure: tt.insecure,
				Credential: &models.RegistryCredential{
					AccessKey:    "user",
					AccessSecret: "*****",
				},
			}
			UpdateRegistryView(reg)

			assert.Equal(t, tt.wantShown, shown, "Verify Cert prompt shows the wrong current value")
			assert.Equal(t, tt.wantInsecure, reg.Insecure)
		})
	}
}

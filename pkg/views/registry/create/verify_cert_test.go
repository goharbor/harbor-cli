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
package create

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/goharbor/go-client/pkg/harbor"
	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/stretchr/testify/assert"
)

// useProviders points the shared Harbor client at a local server that lists
// the given registry providers.
func useProviders(t *testing.T, providers ...string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(providers)
	}))

	utils.ClientOnce = sync.Once{}
	utils.ClientOnce.Do(func() {})
	utils.ClientInstance = utils.GetClientByConfig(&harbor.ClientSetConfig{URL: srv.URL})
	utils.ClientErr = nil

	t.Cleanup(func() {
		srv.Close()
		utils.ClientOnce = sync.Once{}
		utils.ClientInstance = nil
		utils.ClientErr = nil
	})
}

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

func TestCreateRegistryViewVerifyCert(t *testing.T) {
	yes := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}}
	no := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}}
	enter := tea.KeyMsg{Type: tea.KeyEnter}

	tests := []struct {
		name         string
		key          tea.KeyMsg
		wantInsecure bool
	}{
		{"default", enter, false},
		{"answer yes", yes, false},
		{"answer no", no, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useProviders(t, "docker-hub", "harbor")
			var shown bool
			answerVerifyCert(t, tt.key, &shown)

			view := &api.CreateRegView{}
			CreateRegistryView(view)

			assert.True(t, shown, "Verify Cert prompt should default to yes for a new registry")
			assert.Equal(t, tt.wantInsecure, view.Insecure)
		})
	}
}

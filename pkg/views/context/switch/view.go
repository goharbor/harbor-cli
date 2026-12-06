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
	"errors"
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/views/base/selection"
)

func ContextList(contexts []api.ContextListView, activeContext string) (string, error) {
	if len(contexts) == 0 {
		return "", errors.New("no contexts found")
	}

	itemsList := make([]list.Item, len(contexts))

	for i, ctx := range contexts {
		if ctx.Name == activeContext {
			itemsList[i] = "* " + selection.Item(ctx.Name)
		} else {
			itemsList[i] = "  " + selection.Item(ctx.Name)
		}
	}
	m := selection.NewModel(itemsList, "Context")

	p, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if err != nil {
		return "", fmt.Errorf("error running selection program: %w", err)
	}

	return selectedContext(p)
}

// selectedContext extracts the chosen context name from a finished selection
// model and strips the 2-character active/inactive prefix without panicking on
// aborted or empty selections.
func selectedContext(m tea.Model) (string, error) {
	choice, err := selection.Selected(m)
	if err != nil {
		return "", err
	}
	if len(choice) < 2 {
		return choice, nil
	}
	return choice[2:], nil
}

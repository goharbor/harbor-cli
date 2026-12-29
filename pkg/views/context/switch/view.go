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
	"strings"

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
		return "", fmt.Errorf("failed to run the program: %w", err)
	}
	choice, err := selection.Selected(p)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(choice, "* ") {
		choice = strings.TrimPrefix(choice, "* ")
	} else {
		choice = strings.TrimPrefix(choice, "  ")
	}

	return choice, nil
}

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
package immutable

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/views/base/selection"
)

func scopeLabels(scopes map[string][]models.ImmutableSelector) string {
	var labels []string
	for _, name := range slices.Sorted(maps.Keys(scopes)) {
		var selectors []string
		for _, selector := range scopes[name] {
			selectors = append(selectors, selector.Decoration+" "+selector.Pattern)
		}
		if name == "repository" {
			name = "repositories"
		}
		labels = append(labels, fmt.Sprintf("%s [%s]", name, strings.Join(selectors, ", ")))
	}
	return strings.Join(labels, ", ")
}

func ImmutableList(immutablerule []*models.ImmutableRule) (int64, error) {
	itemsList := make([]list.Item, len(immutablerule))

	items := map[string]int64{}
	for i, r := range immutablerule {
		var tags []string
		for _, tag := range r.TagSelectors {
			if tag != nil {
				tags = append(tags, tag.Decoration+" "+tag.Pattern)
			}
		}
		scopes := scopeLabels(r.ScopeSelectors)
		if scopes != "" {
			scopes += ", "
		}
		label := fmt.Sprintf("ID %d: %stags [%s]", r.ID, scopes, strings.Join(tags, ", "))
		items[label] = r.ID
		itemsList[i] = selection.Item(label)
	}

	m := selection.NewModel(itemsList, "Immutable Rule")

	p, err := tea.NewProgram(m, tea.WithAltScreen()).Run()

	if err != nil {
		return 0, fmt.Errorf("error running selection program: %w", err)
	}

	choice, err := selection.Selected(p)
	if err != nil {
		return 0, err
	}
	return items[choice], nil
}

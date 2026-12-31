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
	"errors"

	"github.com/charmbracelet/huh"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
)

type CreateView struct {
	ScopeSelectors ImmutableSelector `json:"scope_selectors,omitempty"`
	TagSelectors   ImmutableSelector `json:"tag_selectors"`
}

type ImmutableSelector struct {
	Decoration string `json:"decoration,omitempty"`
	Pattern    string `json:"pattern,omitempty"`
}

func CreateImmutableView(createView *CreateView) error {
	return selectorForm(&createView.ScopeSelectors, &createView.TagSelectors)
}

// EditImmutableView only offers selectors present in the stored rule.
func EditImmutableView(repo, tag *models.ImmutableSelector) error {
	var scope, tags *ImmutableSelector
	if repo != nil {
		scope = &ImmutableSelector{Decoration: repo.Decoration, Pattern: repo.Pattern}
	}
	if tag != nil {
		tags = &ImmutableSelector{Decoration: tag.Decoration, Pattern: tag.Pattern}
	}
	if err := selectorForm(scope, tags); err != nil {
		return err
	}
	if repo != nil {
		repo.Decoration, repo.Pattern = scope.Decoration, scope.Pattern
	}
	if tag != nil {
		tag.Decoration, tag.Pattern = tags.Decoration, tags.Pattern
	}
	return nil
}

func selectorForm(repo, tag *ImmutableSelector) error {
	var fields []huh.Field
	if repo != nil {
		fields = append(fields, selectorFields(repo, "\nFor the repositories\n", "List of repositories", "repoMatches", "repoExcludes")...)
	}
	if tag != nil {
		fields = append(fields, selectorFields(tag, "Tags\n", "List of Tags", "matches", "excludes")...)
	}
	if len(fields) == 0 {
		return errors.New("rule has no editable selectors")
	}
	return huh.NewForm(huh.NewGroup(fields...)).WithTheme(huh.ThemeCharm()).Run()
}

func selectorFields(selector *ImmutableSelector, title, label, match, exclude string) []huh.Field {
	options := []huh.Option[string]{huh.NewOption("matching", match), huh.NewOption("excluding", exclude)}
	if mode := selector.Decoration; mode != "" && mode != match && mode != exclude {
		options = append(options, huh.NewOption(mode, mode))
	}
	return []huh.Field{
		huh.NewSelect[string]().Title(title).Options(options...).Value(&selector.Decoration),
		huh.NewInput().Title(label).Value(&selector.Pattern).
			Description("Enter multiple comma separated repos,repo*,or **").
			Validate(func(str string) error {
				if str == "" {
					return errors.New("pattern cannot be empty")
				}
				return nil
			}),
	}
}

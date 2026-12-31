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

	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/prompt"
	"github.com/goharbor/harbor-cli/pkg/views/immutable/create"
	immview "github.com/goharbor/harbor-cli/pkg/views/immutable/select"
	"github.com/spf13/cobra"
)

func UpdateImmutableCommand() *cobra.Command {
	var id int64
	var opts create.CreateView
	cmd := &cobra.Command{
		Use:   "update [PROJECT_NAME]",
		Short: "Update an immutable tag rule",
		Long:  "Select a rule by ID or choose it interactively. Edit the first tag and repository selectors. Additional selectors are preserved. Omit edit flags to open the form.",
		Example: `  harbor tag immutable update my-project
  harbor tag immutable update 2024 --id 7 --tag-pattern "release-*"`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("id") && id <= 0 {
				return fmt.Errorf("rule ID must be positive")
			}
			var project string
			if len(args) == 0 {
				name, err := prompt.GetProjectNameFromUser()
				if err != nil {
					return fmt.Errorf("failed to select project: %w", err)
				}
				project = name
			} else {
				project = args[0]
			}
			if project == "" {
				return fmt.Errorf("project name cannot be empty")
			}
			resp, err := api.ListImmutable(project)
			if err != nil {
				return fmt.Errorf("failed to list immutable rules: %w", err)
			}
			if len(resp.Payload) == 0 {
				return fmt.Errorf("no immutable tag rules found in project %q", project)
			}
			ruleID := id
			if !cmd.Flags().Changed("id") {
				ruleID, err = immview.ImmutableList(resp.Payload)
				if err != nil {
					return fmt.Errorf("failed to select immutable rule: %w", err)
				}
			}
			for _, rule := range resp.Payload {
				if rule.ID != ruleID {
					continue
				}
				if err := editRule(cmd, rule, opts); err != nil {
					return fmt.Errorf("failed to edit immutable rule: %w", err)
				}
				if err := api.UpdateImmutable(project, rule); err != nil {
					return fmt.Errorf("failed to update immutable rule: %w", err)
				}
				cmd.Printf("Updated immutable rule %d\n", ruleID)
				return nil
			}
			return fmt.Errorf("immutable rule %d not found in project %q", ruleID, project)
		},
	}
	flags := cmd.Flags()
	flags.Int64Var(&id, "id", 0, "Rule ID (choose interactively if omitted)")
	flags.StringVar(&opts.TagSelectors.Pattern, "tag-pattern", "", "First tag pattern")
	flags.StringVar(&opts.ScopeSelectors.Pattern, "repo-pattern", "", "First repository pattern")
	flags.StringVar(&opts.TagSelectors.Decoration, "tag-decoration", "", "Tag matching mode (matches or excludes)")
	flags.StringVar(&opts.ScopeSelectors.Decoration, "repo-decoration", "", "Repository matching mode (repoMatches or repoExcludes)")
	return cmd
}

// Edit the original rule in place so unrelated selectors and metadata survive the PUT.
func editRule(cmd *cobra.Command, rule *models.ImmutableRule, opts create.CreateView) error {
	flags := cmd.Flags()
	tagEdit := flags.Changed("tag-pattern") || flags.Changed("tag-decoration")
	repoEdit := flags.Changed("repo-pattern") || flags.Changed("repo-decoration")
	repos := rule.ScopeSelectors["repository"]
	var tag, repo *models.ImmutableSelector
	if len(rule.TagSelectors) > 0 {
		tag = rule.TagSelectors[0]
	}
	if len(repos) > 0 {
		repo = &repos[0]
	}
	if !tagEdit && !repoEdit {
		return create.EditImmutableView(repo, tag)
	}
	if tagEdit {
		if tag == nil {
			return fmt.Errorf("rule has no tag selector")
		}
		if flags.Changed("tag-pattern") {
			if opts.TagSelectors.Pattern == "" {
				return fmt.Errorf("tag pattern cannot be empty")
			}
			tag.Pattern = opts.TagSelectors.Pattern
		}
		if flags.Changed("tag-decoration") {
			switch opts.TagSelectors.Decoration {
			case "matches", "excludes":
				tag.Decoration = opts.TagSelectors.Decoration
			default:
				return fmt.Errorf("tag decoration must be matches or excludes")
			}
		}
	}
	if repoEdit {
		if repo == nil {
			return fmt.Errorf("rule has no repository selector")
		}
		if flags.Changed("repo-pattern") {
			if opts.ScopeSelectors.Pattern == "" {
				return fmt.Errorf("repository pattern cannot be empty")
			}
			repo.Pattern = opts.ScopeSelectors.Pattern
		}
		if flags.Changed("repo-decoration") {
			switch opts.ScopeSelectors.Decoration {
			case "repoMatches", "repoExcludes":
				repo.Decoration = opts.ScopeSelectors.Decoration
			default:
				return fmt.Errorf("repository decoration must be repoMatches or repoExcludes")
			}
		}
	}
	return nil
}

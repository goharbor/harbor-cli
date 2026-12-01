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
package retention

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/retention"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/prompt"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/goharbor/harbor-cli/pkg/views/retention/list"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	getRetentionId = api.GetRetentionId
	listRetention  = api.ListRetention
)

func ListRetentionRulesCommand() *cobra.Command {
	var projectName string
	var projectID int

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List tag retention rules of a project",
		Long: `Retrieve and display the tag retention rules for a specific project .

Tag retention rules define policies for automatically keeping or deleting image tags 
within a project. Using this command, you can view the currently configured 
retention rules.

Usage:
  - Specify the project either by name or by ID, but not both.
  - If neither is provided, you will be prompted to select a project.
  - The rules will be displayed in a formatted output.

Examples:
  # List retention rules using project name
  harbor tag retention list --project-name my-project

  # List retention rules using project ID
  harbor tag retention list --project-id 42

  # List retention rules in JSON format
  harbor tag retention list --project-name my-project --output-format json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if projectID != -1 && projectName != "" {
				return fmt.Errorf("cannot specify both --project-id and --project-name flags")
			}

			if projectID == -1 && projectName == "" {
				name, err := prompt.GetProjectNameFromUser()
				if err != nil {
					return err
				}

				projectName = name
			}

			projectIDStr := ""
			isName := true
			if projectID != -1 {
				projectIDStr = strconv.Itoa(projectID)
				isName = false
			} else {
				projectIDStr = projectName
			}

			retentionID, err := getRetentionId(projectIDStr, isName)
			if err != nil {
				return fmt.Errorf("%w", err)
			}

			resp, err := listRetention(retentionID)
			if err != nil {
				return fmt.Errorf("failed to list retention rules: %w", err)
			}

			formatFlag := viper.GetString("output-format")
			if formatFlag != "" {
				return formatRetentionRules(resp, formatFlag)
			}

			if resp.Payload != nil {
				list.ListRetentionRules(resp.Payload.Rules)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&projectName, "project-name", "p", "", "Project name")
	cmd.Flags().IntVarP(&projectID, "project-id", "i", -1, "Project ID")

	return cmd
}

type retentionRuleCSV struct {
	PolicyID       int64  `csv:"policy_id"`
	Algorithm      string `csv:"algorithm"`
	ID             int64  `csv:"id"`
	Priority       int64  `csv:"priority"`
	Disabled       bool   `csv:"disabled"`
	Action         string `csv:"action"`
	Template       string `csv:"template"`
	Params         string `csv:"params"`
	ScopeSelectors string `csv:"scope_selectors"`
	TagSelectors   string `csv:"tag_selectors"`
}

func encodeOptionalJSON(hasData bool, v any) (string, error) {
	if !hasData {
		return "", nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func buildRetentionRuleCSVRows(policy *models.RetentionPolicy) ([]retentionRuleCSV, error) {
	if policy == nil {
		return []retentionRuleCSV{}, nil
	}
	rows := make([]retentionRuleCSV, 0, len(policy.Rules))
	for _, rule := range policy.Rules {
		if rule == nil {
			continue
		}
		params, err := encodeOptionalJSON(len(rule.Params) > 0, rule.Params)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal retention rule params: %w", err)
		}
		scopeSelectors, err := encodeOptionalJSON(len(rule.ScopeSelectors) > 0, rule.ScopeSelectors)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal retention rule scope selectors: %w", err)
		}
		tagSelectors, err := encodeOptionalJSON(len(rule.TagSelectors) > 0, rule.TagSelectors)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal retention rule tag selectors: %w", err)
		}
		rows = append(rows, retentionRuleCSV{
			PolicyID:       policy.ID,
			Algorithm:      policy.Algorithm,
			ID:             rule.ID,
			Priority:       rule.Priority,
			Disabled:       rule.Disabled,
			Action:         rule.Action,
			Template:       rule.Template,
			Params:         params,
			ScopeSelectors: scopeSelectors,
			TagSelectors:   tagSelectors,
		})
	}
	return rows, nil
}

func formatRetentionRules(resp retention.GetRetentionOK, formatFlag string) error {
	if formatFlag == "csv" {
		rows, err := buildRetentionRuleCSVRows(resp.Payload)
		if err != nil {
			return err
		}
		return utils.PrintFormat(rows, formatFlag)
	}
	return utils.PrintFormat(resp.Payload, formatFlag)
}

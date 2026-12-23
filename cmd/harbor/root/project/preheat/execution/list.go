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
package execution

import (
	"fmt"

	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/goharbor/harbor-cli/pkg/views/preheat/execution/list"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func ListExecutionCommand() *cobra.Command {
	var opts api.ListFlags

	cmd := &cobra.Command{
		Use:     "list [PROJECT_NAME|ID] [POLICY_NAME]",
		Short:   "List preheat executions",
		Long:    "List preheat executions under a project",
		Example: `  harbor-cli project preheat execution list [PROJECT_NAME|ID] [POLICY_NAME]`,
		Args:    cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.Page < 1 {
				return fmt.Errorf("page number must be greater than or equal to 1")
			}
			if opts.PageSize <= 0 || opts.PageSize > 100 {
				return fmt.Errorf("page size must be greater than 0 and less than or equal to 100")
			}

			projectName, policyName, err := resolvePolicy(cmd, args)
			if err != nil {
				return err
			}

			log.Debug("Fetching preheat policy executions...")
			resp, err := api.ListPreheatExecutions(projectName, policyName, opts)
			if err != nil {
				if utils.ParseHarborErrorCode(err) == "404" {
					return fmt.Errorf("no executions found for policy %s in project %s", policyName, projectName)
				}
				return fmt.Errorf("failed to list preheat executions: %v", utils.ParseHarborErrorMsg(err))
			}

			if len(resp.Payload) == 0 {
				fmt.Println("No executions found")
				return nil
			}

			FormatFlag := viper.GetString("output-format")
			if FormatFlag != "" {
				err = utils.PrintFormat(resp.Payload, FormatFlag)
				if err != nil {
					return err
				}
			} else {
				list.ListExecutions(resp.Payload)
			}
			return nil
		},
	}

	flags := cmd.Flags()
	flags.Bool("id", false, "Use project ID instead of name")
	flags.Int64VarP(&opts.Page, "page", "", 1, "Page number")
	flags.Int64VarP(&opts.PageSize, "page-size", "", 10, "Size of per page")
	flags.StringVarP(&opts.Q, "query", "q", "", "Query string to query resources")
	flags.StringVarP(&opts.Sort, "sort", "", "", "Sort the resource list in ascending or descending order")

	return cmd
}

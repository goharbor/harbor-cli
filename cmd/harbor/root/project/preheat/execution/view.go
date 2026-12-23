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
	"github.com/goharbor/harbor-cli/pkg/views/preheat/execution/view"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func ViewExecutionCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "view [PROJECT_NAME|ID] [POLICY_NAME] [EXECUTION_ID]",
		Short:   "View preheat execution details",
		Long:    "Get details of a specific P2P preheat execution under a project",
		Example: `  harbor-cli project preheat execution view [PROJECT_NAME|ID] [POLICY_NAME] [EXECUTION_ID]`,
		Args:    cobra.MaximumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := Resolve(cmd, args)
			if err != nil {
				return err
			}

			log.Debug("Fetching preheat execution details...")
			resp, err := api.GetPreheatExecution(ref.Project, ref.Policy, ref.ID)
			if err != nil {
				if utils.ParseHarborErrorCode(err) == "404" {
					return fmt.Errorf("no execution found for execution ID %d in policy %s in project %s", ref.ID, ref.Policy, ref.Project)
				}
				return fmt.Errorf("failed to view preheat execution: %v", utils.ParseHarborErrorMsg(err))
			}

			FormatFlag := viper.GetString("output-format")
			if FormatFlag != "" {
				err = utils.PrintFormat(resp.Payload, FormatFlag)
				if err != nil {
					return err
				}
			} else {
				view.ViewExecution(resp.Payload)
			}
			return nil
		},
	}

	flags := cmd.Flags()
	flags.Bool("id", false, "Use project ID instead of name")

	return cmd
}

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

package member

import (
	"fmt"
	"strconv"

	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/prompt"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/goharbor/harbor-cli/pkg/views/member/view"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func ViewMemberCommand() *cobra.Command {
	var opts api.GetMemberOptions
	var isID bool
	var wide bool

	cmd := &cobra.Command{
		Use:   "view [projectName] [memberID]",
		Short: "view member in a project",
		Long:  "view member details in a project by member ID",
		Example: `  harbor project member view my-project 5
  harbor project member view my-project --wide`,
		Args: cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			if len(args) >= 1 {
				opts.ProjectNameOrID = args[0]
			} else if isID {
				projectID, err := prompt.GetProjectIDFromUser()
				if err != nil {
					return fmt.Errorf("failed to get project id: %v", utils.ParseHarborErrorMsg(err))
				}
				opts.ProjectNameOrID = strconv.FormatInt(projectID, 10)
			} else {
				opts.ProjectNameOrID, err = prompt.GetProjectNameFromUser()
				if err != nil {
					return fmt.Errorf("failed to get project name: %v", utils.ParseHarborErrorMsg(err))
				}
			}

			opts.XIsResourceName = !isID

			if len(args) == 2 {
				id, err := strconv.ParseInt(args[1], 10, 64)
				if err != nil || id <= 0 {
					return fmt.Errorf("invalid member ID %q: must be a positive integer", args[1])
				}
				opts.ID = id
			} else {
				opts.ID, err = prompt.GetMemberIDFromUserByProject(opts.ProjectNameOrID, "", opts.XIsResourceName)
				if err != nil {
					return fmt.Errorf("failed to get project member: %v", utils.ParseHarborErrorMsg(err))
				}
				if opts.ID == 0 {
					return fmt.Errorf("no members found in project")
				}
			}

			memberResp, err := api.GetMember(opts)
			if err != nil {
				if utils.ParseHarborErrorCode(err) == "404" {
					return fmt.Errorf("member %d not found in project %s", opts.ID, opts.ProjectNameOrID)
				}
				return fmt.Errorf("failed to get project member: %v", utils.ParseHarborErrorMsg(err))
			}
			if memberResp == nil || memberResp.Payload == nil {
				return fmt.Errorf("member %d not found in project %s", opts.ID, opts.ProjectNameOrID)
			}

			formatFlag := viper.GetString("output-format")
			if formatFlag != "" {
				return utils.PrintFormat(memberResp.Payload, formatFlag)
			}

			view.ViewMember(memberResp.Payload, wide || viper.GetBool("verbose"))
			return nil
		},
	}

	flags := cmd.Flags()
	flags.BoolVar(&isID, "id", false, "parses projectName as an ID")
	flags.BoolVar(&wide, "wide", false, "show extended member details")

	return cmd
}

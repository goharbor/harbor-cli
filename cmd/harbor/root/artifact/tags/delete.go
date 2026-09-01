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
package artifacttags

import (
	"fmt"

	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/prompt"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/spf13/cobra"
)

func DeleteTagsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "delete",
		Short:   "Delete a tag of an artifact",
		Example: `harbor artifact tags delete <project>/<repository>/<reference> <tag>`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 || len(args) == 2 {
				return nil
			}
			return fmt.Errorf("requires either 0 arguments (interactive mode) or 2 arguments (<project>/<repository>/<reference> <tag>), got %d", len(args))
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			var projectName, repoName, reference string
			var tagName string
			if len(args) > 0 {
				projectName, repoName, reference, err = utils.ParseProjectRepoReference(args[0])
				if err != nil {
					return fmt.Errorf("failed to parse project/repo/reference: %v", err)
				}

				tagName = args[1]
			} else {
				projectName, err = prompt.GetProjectNameFromUser()
				if err != nil {
					return fmt.Errorf("failed to get project name: %v", utils.ParseHarborErrorMsg(err))
				}

				repoName, err = prompt.GetRepoNameFromUser(projectName)
				if err != nil {
					return fmt.Errorf("failed to get repository name: %v", utils.ParseHarborErrorMsg(err))
				}
				reference, err = prompt.GetReferenceFromUser(repoName, projectName)
				if err != nil {
					return fmt.Errorf("failed to get artifact reference: %v", utils.ParseHarborErrorMsg(err))
				}
				tagName, err = prompt.GetTagFromUser(repoName, projectName, reference)
				if err != nil {
					return fmt.Errorf("failed to get tag: %v", utils.ParseHarborErrorMsg(err))
				}
			}

			err = api.DeleteTag(projectName, repoName, reference, tagName)
			if err != nil {
				return fmt.Errorf("failed to delete tag: %v", err)
			}

			return nil
		},
	}

	return cmd
}

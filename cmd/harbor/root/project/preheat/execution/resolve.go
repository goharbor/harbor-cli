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
	"strconv"

	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/prompt"
	"github.com/goharbor/harbor-cli/pkg/utils"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

// Reference identifies an execution under a project's preheat policy.
type Reference struct {
	Project string
	Policy  string
	ID      int64
}

func resolvePolicy(cmd *cobra.Command, args []string) (string, string, error) {
	byID, err := cmd.Flags().GetBool("id")
	if err != nil {
		return "", "", err
	}
	var projectName string
	switch {
	case len(args) == 0 && byID:
		return "", "", fmt.Errorf("project ID must be provided when using --id")
	case len(args) == 0:
		log.Debug("No project name provided, prompting user")
		projectName, err = prompt.GetProjectNameFromUser()
		if err != nil {
			return "", "", fmt.Errorf("failed to get project name: %s", utils.ParseHarborErrorMsg(err))
		}
	case byID:
		project, err := api.GetProject(args[0], true)
		if err != nil {
			return "", "", fmt.Errorf("failed to resolve project ID: %s", utils.ParseHarborErrorMsg(err))
		}
		projectName = project.Payload.Name
	default:
		projectName = args[0]
	}

	if len(args) >= 2 {
		return projectName, args[1], nil
	}
	log.Debug("No policy name provided, prompting user")
	policyName, err := prompt.GetPreheatPolicyNameFromUser(projectName)
	if err != nil {
		return "", "", fmt.Errorf("failed to get policy name: %s", utils.ParseHarborErrorMsg(err))
	}
	return projectName, policyName, nil
}

// Resolve looks up a project by ID when requested and prompts for missing arguments.
func Resolve(cmd *cobra.Command, args []string) (Reference, error) {
	var ref Reference
	var err error
	ref.Project, ref.Policy, err = resolvePolicy(cmd, args)
	if err != nil {
		return ref, err
	}
	if len(args) >= 3 {
		ref.ID, err = strconv.ParseInt(args[2], 10, 64)
		if err != nil {
			return ref, fmt.Errorf("invalid execution ID %q: %w", args[2], err)
		}
	} else {
		log.Debug("No execution ID provided, prompting user")
		ref.ID, err = prompt.GetPreheatPolicyExecIDFromUser(ref.Project, ref.Policy)
		if err != nil {
			return ref, fmt.Errorf("failed to get execution id: %s", utils.ParseHarborErrorMsg(err))
		}
	}
	return ref, nil
}

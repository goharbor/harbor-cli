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
package project

import (
	"github.com/goharbor/harbor-cli/cmd/harbor/root/project/preheat"
	"github.com/spf13/cobra"
)

func Preheat() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "preheat",
		Aliases: []string{"p2p"},
		Short:   "Manage project preheat resources",
		Long:    "Manage project-scoped P2P preheat policies, executions, and tasks in Harbor",
		Example: `  harbor project preheat policy list [PROJECT_NAME]
  harbor project preheat policy list [PROJECT_ID] --id
  harbor project preheat policy create -f [CONFIG_FILE]
  harbor project preheat policy start [PROJECT_NAME] [POLICY_NAME]`,
	}
	cmd.AddCommand(
		preheat.PolicyCommand(),
		preheat.ExecutionCommand(),
		preheat.TaskCommand(),
	)

	return cmd
}

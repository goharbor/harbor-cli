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
package cve

import (
	"fmt"
	"strings"

	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/views/cveallowlist/update"
	"github.com/spf13/cobra"
)

var updateSystemCve = api.UpdateSystemCve

func AddCveAllowlistCommand() *cobra.Command {
	var opts update.UpdateView

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add cve allowlist",
		Long:  "Create allowlist of CVEs to ignore during vulnerability scanning",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("cveid") && strings.TrimSpace(opts.CveId) == "" {
				return fmt.Errorf("--cveid cannot be empty")
			}
			if !opts.IsExpire && strings.TrimSpace(opts.ExpireDate) != "" {
				return fmt.Errorf("--isexpire must be set when --expiredate is provided")
			}

			var err error
			updateView := &update.UpdateView{
				CveId:      opts.CveId,
				IsExpire:   opts.IsExpire,
				ExpireDate: opts.ExpireDate,
			}

			if strings.TrimSpace(opts.CveId) != "" {
				if opts.IsExpire && strings.TrimSpace(opts.ExpireDate) == "" {
					return fmt.Errorf("--expiredate is required when --isexpire is set")
				}
				err = updateSystemCve(*updateView)
			} else {
				err = updatecveView(updateView)
			}
			if err != nil {
				return fmt.Errorf("failed to add cveallowlist: %v", err)
			}
			return nil
		},
	}

	flags := cmd.Flags()
	flags.BoolVarP(&opts.IsExpire, "isexpire", "i", false, "Indicates whether the CVE entries should have an expiration date. Set to true to specify an expiration date")
	flags.StringVarP(&opts.CveId, "cveid", "n", "", "Comma-separated list of CVE IDs to be added to the allowlist")
	flags.StringVarP(&opts.ExpireDate, "expiredate", "d", "", "Specifies the expiration date for the CVE entries in the format 'YYYY-MM-DD'")

	return cmd
}

func updatecveView(updateView *update.UpdateView) error {
	if updateView == nil {
		updateView = &update.UpdateView{}
	}

	if err := update.UpdateCveView(updateView); err != nil {
		return err
	}
	return updateSystemCve(*updateView)
}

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
package gc

import (
	"fmt"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/goharbor/harbor-cli/pkg/views/gc/list"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var listGCHistory = api.ListGCHistory

// HistoryCommand creates the gc history command
func HistoryCommand() *cobra.Command {
	var opts api.ListFlags

	cmd := &cobra.Command{
		Use:   "history",
		Short: "List garbage collection runs",
		Long:  "List past and running garbage collection jobs with their status and parameters.",
		Example: `  harbor gc history
  harbor gc history --page 2 --page-size 10
  harbor gc history --sort -creation_time
  harbor gc history --output-format json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := utils.ValidatePagination(opts.Page, opts.PageSize); err != nil {
				return err
			}

			history, err := fetchGCHistory(opts)
			if err != nil {
				return fmt.Errorf("failed to get GC history: %v", utils.ParseHarborErrorMsg(err))
			}

			if formatFlag := viper.GetString("output-format"); formatFlag != "" {
				// Print an empty list as [] rather than null.
				if history == nil {
					history = []*models.GCHistory{}
				}
				return utils.PrintFormat(history, formatFlag)
			}

			if len(history) == 0 {
				fmt.Println("No GC history found")
				return nil
			}
			return list.ListGCHistory(history)
		},
	}

	flags := cmd.Flags()
	flags.Int64VarP(&opts.Page, "page", "", 1, "Page number")
	flags.Int64VarP(&opts.PageSize, "page-size", "", 0, "Size of per page (0 to fetch all)")
	flags.StringVarP(&opts.Sort, "sort", "", "", "Sort the runs by a field, prefix with - for descending (e.g. -creation_time)")

	return cmd
}

// fetchGCHistory returns the requested page, or every page when the page
// size is 0.
func fetchGCHistory(opts api.ListFlags) ([]*models.GCHistory, error) {
	if opts.PageSize != 0 {
		return listGCHistory(opts)
	}

	var history []*models.GCHistory
	opts.Page = 1
	opts.PageSize = utils.MaxPageSize
	for {
		page, err := listGCHistory(opts)
		if err != nil {
			return nil, err
		}
		history = append(history, page...)
		if int64(len(page)) < opts.PageSize {
			return history, nil
		}
		opts.Page++
	}
}

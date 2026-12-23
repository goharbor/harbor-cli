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
package preheat

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"unicode"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/cmd/harbor/root/project/preheat/execution"
	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/utils"
	taskview "github.com/goharbor/harbor-cli/pkg/views/preheat/task"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func TaskCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "task", Short: "Inspect the tasks of a preheat execution"}
	cmd.PersistentFlags().Bool("id", false, "Use a project ID instead of a project name")
	cmd.AddCommand(listTasksCommand(), taskLogCommand())
	return cmd
}

func resolveTaskExecution(cmd *cobra.Command, args []string) (execution.Reference, error) {
	ref, err := execution.Resolve(cmd, args)
	if err == nil && ref.ID <= 0 {
		return ref, fmt.Errorf("execution ID must be a positive integer, got %d", ref.ID)
	}
	return ref, err
}

func parseTaskID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("task ID must be a positive integer, got %q", value)
	}
	return id, nil
}

func listTasksCommand() *cobra.Command {
	var opts api.ListFlags
	cmd := &cobra.Command{
		Use:     "list [PROJECT] [POLICY] [EXECUTION_ID]",
		Short:   "List the artifact tasks of a preheat execution",
		Example: "  harbor project preheat task list library warm-cache 42 --sort=-id",
		Args:    cobra.MaximumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := utils.ValidatePagination(opts.Page, opts.PageSize); err != nil {
				return err
			}
			if opts.PageSize == 0 {
				return fmt.Errorf("page size must be greater than zero")
			}
			ref, err := resolveTaskExecution(cmd, args)
			if err != nil {
				return err
			}
			tasks, err := api.ListPreheatTasks(ref.Project, ref.Policy, ref.ID, opts)
			if err != nil {
				return fmt.Errorf("list preheat tasks: %s", utils.ParseHarborErrorMsg(err))
			}
			if format := viper.GetString("output-format"); format != "" {
				if tasks == nil {
					tasks = []*models.Task{}
				}
				return utils.PrintFormat(tasks, format)
			}
			_, err = io.WriteString(cmd.OutOrStdout(), taskview.Table(tasks))
			return err
		},
	}
	cmd.Flags().Int64Var(&opts.Page, "page", 1, "Page number")
	cmd.Flags().Int64Var(&opts.PageSize, "page-size", 10, "Tasks per page (1-100)")
	cmd.Flags().StringVarP(&opts.Q, "query", "q", "", "Filter tasks with a Harbor query")
	cmd.Flags().StringVar(&opts.Sort, "sort", "", "Sort tasks by field")
	return cmd
}

func taskLogCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "log [PROJECT] [POLICY] [EXECUTION_ID] [TASK_ID]",
		Short: "Print the log of a preheat task",
		Long: "Print the task log as plain text by default. CSV output includes the task ID and log in one record. " +
			"CSV prefixes logs that could be interpreted as spreadsheet formulas with 'log: '.",
		Example: "  harbor project preheat task log library warm-cache 42 17",
		Args:    cobra.MaximumNArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			format := viper.GetString("output-format")
			if format != "" && format != "json" && format != "yaml" && format != "csv" {
				return fmt.Errorf("preheat task logs support plain text, JSON, YAML, or CSV")
			}
			ref, err := resolveTaskExecution(cmd, args)
			if err != nil {
				return err
			}
			var taskID int64
			if len(args) == 4 {
				taskID, err = parseTaskID(args[3])
			} else {
				taskID, err = selectTask(ref)
			}
			if err != nil {
				return err
			}
			logText, err := api.GetPreheatTaskLog(ref.Project, ref.Policy, ref.ID, taskID)
			if err != nil {
				return fmt.Errorf("get preheat task log: %s", utils.ParseHarborErrorMsg(err))
			}
			if format == "csv" {
				return csv.NewWriter(cmd.OutOrStdout()).WriteAll([][]string{
					{"task_id", "log"},
					{strconv.FormatInt(taskID, 10), csvLogCell(logText)},
				})
			}
			if format != "" {
				return utils.PrintFormat(logText, format)
			}
			_, err = io.WriteString(cmd.OutOrStdout(), logText)
			return err
		},
	}
}

func csvLogCell(text string) string {
	// Some spreadsheet importers ignore leading whitespace and invisible characters.
	for _, r := range text {
		switch r {
		case '=', '+', '-', '@', '＝', '＋', '－', '＠', '\t', '\r', '\n':
			return "log: " + text
		}
		if !unicode.IsSpace(r) && !unicode.In(r, unicode.Cc, unicode.Cf) {
			break
		}
	}
	return text
}

func selectTask(ref execution.Reference) (int64, error) {
	var tasks []*models.Task
	for page := int64(1); ; page++ {
		batch, err := api.ListPreheatTasks(ref.Project, ref.Policy, ref.ID, api.ListFlags{Page: page, PageSize: utils.MaxPageSize})
		if err != nil {
			return 0, fmt.Errorf("list preheat tasks: %s", utils.ParseHarborErrorMsg(err))
		}
		tasks = append(tasks, batch...)
		if len(batch) < int(utils.MaxPageSize) {
			return taskview.Select(tasks)
		}
	}
}

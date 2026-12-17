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
package list

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/goharbor/harbor-cli/pkg/views/base/tablelist"
)

var columns = []table.Column{
	{Title: "ID", Width: tablelist.WidthS},
	{Title: "Type", Width: tablelist.WidthM},
	{Title: "Status", Width: tablelist.WidthM},
	{Title: "Dry Run", Width: tablelist.WidthS},
	{Title: "Delete Untagged", Width: tablelist.WidthL},
	{Title: "Workers", Width: tablelist.WidthS},
	{Title: "Created", Width: tablelist.WidthL},
	{Title: "Updated", Width: tablelist.WidthL},
}

// placeholder is shown for a value Harbor did not report.
const placeholder = "-"

// gcParameters holds the job parameters shown in the table. Harbor sends
// them as a JSON string in job_parameters.
type gcParameters struct {
	DryRun         *bool
	DeleteUntagged *bool
	Workers        *int
}

// ListGCHistory shows the garbage collection runs as a table.
func ListGCHistory(history []*models.GCHistory) error {
	rows, err := historyRows(history)
	if err != nil {
		return err
	}

	m := tablelist.NewModel(columns, rows, len(rows))
	if _, err := tea.NewProgram(m).Run(); err != nil {
		return fmt.Errorf("failed to render GC history: %w", err)
	}
	return nil
}

func historyRows(history []*models.GCHistory) ([]table.Row, error) {
	rows := make([]table.Row, 0, len(history))
	for _, run := range history {
		if run == nil {
			continue
		}

		created, err := utils.FormatCreatedTime(run.CreationTime.String())
		if err != nil {
			return nil, fmt.Errorf("invalid creation time for GC run %d: %w", run.ID, err)
		}
		updated, err := utils.FormatCreatedTime(run.UpdateTime.String())
		if err != nil {
			return nil, fmt.Errorf("invalid update time for GC run %d: %w", run.ID, err)
		}

		params := parseParameters(run.JobParameters)
		rows = append(rows, table.Row{
			strconv.FormatInt(run.ID, 10),
			orPlaceholder(run.JobKind),
			orPlaceholder(run.JobStatus),
			boolCell(params.DryRun),
			boolCell(params.DeleteUntagged),
			intCell(params.Workers),
			created,
			updated,
		})
	}
	return rows, nil
}

// parseParameters reads the job parameters. Each value is decoded on its
// own, so a missing or malformed value leaves only its field nil and the
// table shows a placeholder for it.
func parseParameters(raw string) gcParameters {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		return gcParameters{}
	}
	return gcParameters{
		DryRun:         decodeField[bool](fields["dry_run"]),
		DeleteUntagged: decodeField[bool](fields["delete_untagged"]),
		Workers:        decodeField[int](fields["workers"]),
	}
}

// decodeField returns nil when the value is missing, null or of the wrong
// type.
func decodeField[T any](raw json.RawMessage) *T {
	if raw == nil || string(raw) == "null" {
		return nil
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil
	}
	return &v
}

func boolCell(v *bool) string {
	if v == nil {
		return placeholder
	}
	if *v {
		return "True"
	}
	return "False"
}

func intCell(v *int) string {
	if v == nil {
		return placeholder
	}
	return strconv.Itoa(*v)
}

func orPlaceholder(s string) string {
	if s == "" {
		return placeholder
	}
	return s
}

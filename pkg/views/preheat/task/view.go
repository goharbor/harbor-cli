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
package task

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/huh"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/views/base/tablelist"
)

func artifactName(task *models.Task) string {
	name, _ := task.ExtraAttrs["artifact"].(string)
	if name == "" {
		return "-"
	}
	return name
}

func Table(tasks []*models.Task) string {
	if len(tasks) == 0 {
		return "No preheat tasks found\n"
	}
	columns := []table.Column{
		{Title: "ID", Width: tablelist.WidthS},
		{Title: "Status", Width: tablelist.WidthM},
		{Title: "Artifact", Width: tablelist.Width3XL},
		{Title: "Runs", Width: tablelist.WidthS},
	}
	rows := make([]table.Row, 0, len(tasks))
	for _, task := range tasks {
		rows = append(rows, table.Row{strconv.FormatInt(task.ID, 10), task.Status, artifactName(task), strconv.Itoa(int(task.RunCount))})
	}
	return tablelist.NewModel(columns, rows, len(rows)).View()
}

func Select(tasks []*models.Task) (int64, error) {
	if len(tasks) == 0 {
		return 0, fmt.Errorf("no preheat tasks found")
	}
	options := make([]huh.Option[int64], 0, len(tasks))
	for _, task := range tasks {
		label := fmt.Sprintf("%d  %s  %s", task.ID, task.Status, artifactName(task))
		options = append(options, huh.NewOption(label, task.ID))
	}
	var id int64
	err := huh.NewSelect[int64]().Title("Select a preheat task").Options(options...).Value(&id).Run()
	return id, err
}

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
package api

import (
	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/gc"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/utils"
)

// ListGCHistory returns one page of garbage collection runs.
func ListGCHistory(opts ListFlags) ([]*models.GCHistory, error) {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return nil, err
	}

	params := &gc.GetGCHistoryParams{
		Page:     &opts.Page,
		PageSize: &opts.PageSize,
	}
	if opts.Sort != "" {
		params.Sort = &opts.Sort
	}

	response, err := client.GC.GetGCHistory(ctx, params)
	if err != nil {
		return nil, err
	}
	return response.Payload, nil
}

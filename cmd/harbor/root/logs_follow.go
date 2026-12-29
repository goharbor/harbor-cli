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
package root

import (
	"fmt"
	"sort"
	"time"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
)

// followLogCursor remembers the newest time seen and the entries already
// printed at that time, so later entries with the same timestamp are kept.
type followLogCursor struct {
	last *time.Time
	seen map[string]bool
}

func followLogKey(entry *models.AuditLogExt) string {
	if entry.ID != 0 {
		return fmt.Sprintf("id:%d", entry.ID)
	}
	return fmt.Sprintf("fields:%q", []string{entry.Username, entry.Operation, entry.ResourceType, entry.Resource, fmt.Sprint(entry.OperationResult)})
}

// selectNew returns audit logs not printed before, oldest first, regardless of
// the order requested with --sort. The cursor never moves backwards.
func (c *followLogCursor) selectNew(payload []*models.AuditLogExt) []*models.AuditLogExt {
	first := c.last == nil
	previous := c.last
	newest := c.last
	if c.seen == nil {
		c.seen = make(map[string]bool)
	}

	for _, entry := range payload {
		if entry == nil {
			continue
		}
		t := time.Time(entry.OpTime)
		if !t.IsZero() && (newest == nil || t.After(*newest)) {
			copied := t
			newest = &copied
		}
	}

	advanced := newest != nil && (previous == nil || newest.After(*previous))
	nextSeen := c.seen
	if advanced {
		nextSeen = make(map[string]bool)
	}
	pageSeen := make(map[string]bool)
	newLogs := make([]*models.AuditLogExt, 0, len(payload))
	for _, entry := range payload {
		if entry == nil {
			continue
		}
		t := time.Time(entry.OpTime)
		if t.IsZero() {
			if first {
				newLogs = append(newLogs, entry)
			}
			continue
		}
		key := followLogKey(entry)
		if previous != nil {
			if t.Before(*previous) {
				continue
			}
			if t.Equal(*previous) && c.seen[key] {
				continue
			}
		}
		if entry.ID != 0 {
			if pageSeen[key] {
				continue
			}
			pageSeen[key] = true
		}
		newLogs = append(newLogs, entry)
		if t.Equal(*newest) {
			nextSeen[key] = true
		}
	}
	c.last = newest
	c.seen = nextSeen

	sort.SliceStable(newLogs, func(i, j int) bool {
		a, b := time.Time(newLogs[i].OpTime), time.Time(newLogs[j].OpTime)
		if a.Equal(b) {
			return newLogs[i].ID < newLogs[j].ID
		}
		return a.Before(b)
	})
	return newLogs
}

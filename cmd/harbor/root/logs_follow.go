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
	"sort"
	"time"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
)

// selectNewFollowLogs returns the audit logs that follow lastLogTime, oldest first,
// and the newest op_time on the page. Harbor returns audit logs newest first by
// default, and --sort op_time returns them oldest first, so the newest time is
// taken from the whole page rather than from the first entry.
func selectNewFollowLogs(payload []*models.AuditLogExt, lastLogTime *time.Time) ([]*models.AuditLogExt, *time.Time) {
	var newest *time.Time
	newLogs := make([]*models.AuditLogExt, 0, len(payload))
	for _, logEntry := range payload {
		if logEntry == nil {
			continue
		}
		logTime := time.Time(logEntry.OpTime)
		if logTime.IsZero() {
			if lastLogTime == nil {
				newLogs = append(newLogs, logEntry)
			}
			continue
		}
		if newest == nil || logTime.After(*newest) {
			copied := logTime
			newest = &copied
		}
		if lastLogTime == nil || logTime.After(*lastLogTime) {
			newLogs = append(newLogs, logEntry)
		}
	}

	sort.SliceStable(newLogs, func(i, j int) bool {
		return time.Time(newLogs[i].OpTime).Before(time.Time(newLogs[j].OpTime))
	})

	if newest == nil {
		return newLogs, lastLogTime
	}
	return newLogs, newest
}

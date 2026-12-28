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
	"testing"
	"time"

	"github.com/go-openapi/strfmt"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func auditLog(id int64, at time.Time) *models.AuditLogExt {
	return &models.AuditLogExt{ID: id, OpTime: strfmt.DateTime(at)}
}

func logIDs(logs []*models.AuditLogExt) []int64 {
	ids := make([]int64, 0, len(logs))
	for _, entry := range logs {
		ids = append(ids, entry.ID)
	}
	return ids
}

func TestSelectNewFollowLogs(t *testing.T) {
	base := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	older := auditLog(1, base)
	middle := auditLog(2, base.Add(time.Minute))
	newer := auditLog(3, base.Add(2*time.Minute))

	t.Run("first page is printed oldest first when the API returns newest first", func(t *testing.T) {
		got, last := selectNewFollowLogs([]*models.AuditLogExt{newer, middle, older}, nil)
		assert.Equal(t, []int64{1, 2, 3}, logIDs(got))
		require.NotNil(t, last)
		assert.True(t, last.Equal(base.Add(2*time.Minute)))
	})

	t.Run("first page is printed oldest first when the API returns oldest first", func(t *testing.T) {
		got, last := selectNewFollowLogs([]*models.AuditLogExt{older, middle, newer}, nil)
		assert.Equal(t, []int64{1, 2, 3}, logIDs(got))
		require.NotNil(t, last)
		assert.True(t, last.Equal(base.Add(2*time.Minute)))
	})

	t.Run("ascending page does not repeat entries already seen", func(t *testing.T) {
		_, last := selectNewFollowLogs([]*models.AuditLogExt{older, middle, newer}, nil)
		got, next := selectNewFollowLogs([]*models.AuditLogExt{older, middle, newer}, last)
		assert.Empty(t, got)
		require.NotNil(t, next)
		assert.True(t, next.Equal(base.Add(2*time.Minute)))
	})

	t.Run("only entries newer than the last seen time are returned, oldest first", func(t *testing.T) {
		_, last := selectNewFollowLogs([]*models.AuditLogExt{newer, middle, older}, nil)
		later := auditLog(4, base.Add(3*time.Minute))
		latest := auditLog(5, base.Add(4*time.Minute))
		got, next := selectNewFollowLogs([]*models.AuditLogExt{latest, later, newer, middle}, last)
		assert.Equal(t, []int64{4, 5}, logIDs(got))
		require.NotNil(t, next)
		assert.True(t, next.Equal(base.Add(4*time.Minute)))
	})
}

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
package scan_all

import (
	"testing"
)

func TestPredefinedScheduleCrons(t *testing.T) {
	tests := []struct {
		scheduleType string
		want         string
	}{
		{scheduleType: "Hourly", want: "0 0 * * * *"},
		{scheduleType: "Daily", want: "0 0 0 * * *"},
		{scheduleType: "Weekly", want: "0 0 0 * * 0"},
	}

	for _, tt := range tests {
		t.Run(tt.scheduleType, func(t *testing.T) {
			got, ok := predefinedScheduleCrons[tt.scheduleType]
			if !ok {
				t.Fatalf("no cron for schedule type %q", tt.scheduleType)
			}
			if got != tt.want {
				t.Errorf("cron for %q = %q, want %q", tt.scheduleType, got, tt.want)
			}
			if err := validateCron(got); err != nil {
				t.Errorf("cron %q for %q is not valid: %v", got, tt.scheduleType, err)
			}
		})
	}
}

func TestPredefinedScheduleCronsAreDistinct(t *testing.T) {
	seen := make(map[string]string)
	for scheduleType, cron := range predefinedScheduleCrons {
		if other, ok := seen[cron]; ok {
			t.Errorf("%q and %q share the cron %q", scheduleType, other, cron)
		}
		seen[cron] = scheduleType
	}
}

func TestUpdatePredefinedScheduleRejectsUnknownType(t *testing.T) {
	// Must fail before any API call is made.
	if err := updatePredefinedSchedule("Custom"); err == nil {
		t.Fatal("expected an error for a type without a predefined cron")
	}
}

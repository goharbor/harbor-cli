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
package retention

import (
	"bytes"
	"encoding/csv"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/retention"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleRetentionOK() retention.GetRetentionOK {
	return retention.GetRetentionOK{
		Payload: &models.RetentionPolicy{
			Algorithm: "or",
			ID:        42,
			Rules: []*models.RetentionRule{
				{
					ID:       101,
					Action:   "retain",
					Priority: 1,
					Template: "always",
				},
				{
					ID:       102,
					Action:   "retain",
					Priority: 2,
					Disabled: true,
					Template: "latestPushedK",
					Params: map[string]interface{}{
						"latestPushedK": 5,
					},
					ScopeSelectors: map[string][]models.RetentionSelector{
						"repository": {
							{
								Decoration: "repoMatches",
								Kind:       "doublestar",
								Pattern:    "**",
							},
						},
					},
					TagSelectors: []*models.RetentionSelector{
						{
							Decoration: "matches",
							Kind:       "doublestar",
							Pattern:    "v*",
						},
					},
				},
			},
		},
	}
}

func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	defer func() {
		os.Stdout = oldStdout
	}()

	runErr := fn()
	_ = w.Close()

	var buf bytes.Buffer
	_, copyErr := io.Copy(&buf, r)
	require.NoError(t, copyErr)
	_ = r.Close()
	return buf.String(), runErr
}

func TestListRetentionRulesCommand_ConflictingFlags(t *testing.T) {
	cmd := ListRetentionRulesCommand()

	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"--project-id", "1", "--project-name", "my-project"})

	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot specify both --project-id and --project-name flags")
}

func TestFormatRetentionRules(t *testing.T) {
	resp := sampleRetentionOK()

	tests := []struct {
		name          string
		format        string
		expectError   bool
		expectedTexts []string
	}{
		{
			name:        "JSON formats resp.Payload directly without Swagger envelope",
			format:      "json",
			expectError: false,
			expectedTexts: []string{
				`"algorithm": "or"`,
				`"id": 42`,
				`"action": "retain"`,
			},
		},
		{
			name:        "YAML formats resp.Payload as valid YAML",
			format:      "yaml",
			expectError: false,
			expectedTexts: []string{
				"algorithm: or",
				"id: 42",
				"action: retain",
			},
		},
		{
			name:        "CSV emits one row per rule and preserves params",
			format:      "csv",
			expectError: false,
			expectedTexts: []string{
				"policy_id,algorithm,id,priority,disabled,action,template,params,scope_selectors,tag_selectors",
				"42,or,101,1,false,retain,always,,,",
				`42,or,102,2,true,retain,latestPushedK,"{""latestPushedK"":5}"`,
			},
		},
		{
			name:        "Unsupported format returns formatting error",
			format:      "invalid",
			expectError: true,
			expectedTexts: []string{
				"unable to output in the specified 'invalid' format",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := captureStdout(t, func() error {
				return formatRetentionRules(resp, tt.format)
			})

			if tt.expectError {
				require.Error(t, err)
				for _, text := range tt.expectedTexts {
					assert.Contains(t, err.Error(), text)
				}
			} else {
				require.NoError(t, err)
				// Verify Swagger envelope {"Payload": ...} is not present
				assert.NotContains(t, output, `"Payload":`)
				for _, text := range tt.expectedTexts {
					assert.Contains(t, output, text)
				}
			}
		})
	}

	t.Run("CSV handles empty rules and nil payload without panic", func(t *testing.T) {
		for _, emptyResp := range []retention.GetRetentionOK{
			{},
			{Payload: &models.RetentionPolicy{ID: 42, Algorithm: "or"}},
		} {
			output, err := captureStdout(t, func() error {
				return formatRetentionRules(emptyResp, "csv")
			})
			require.NoError(t, err)
			records, parseErr := csv.NewReader(strings.NewReader(output)).ReadAll()
			require.NoError(t, parseErr)
			require.Len(t, records, 1)
			assert.Equal(t, []string{
				"policy_id", "algorithm", "id", "priority", "disabled",
				"action", "template", "params", "scope_selectors", "tag_selectors",
			}, records[0])
		}
	})
}

func TestListRetentionRulesCommand_Execution(t *testing.T) {
	origGetRetentionId := getRetentionId
	origListRetention := listRetention
	t.Cleanup(func() {
		getRetentionId = origGetRetentionId
		listRetention = origListRetention
		viper.Set("output-format", "")
	})

	getRetentionId = func(projectIDStr string, isName bool) (string, error) {
		assert.Equal(t, "my-project", projectIDStr)
		assert.True(t, isName)
		return "10", nil
	}
	listRetention = func(retentionID string) (retention.GetRetentionOK, error) {
		assert.Equal(t, "10", retentionID)
		return sampleRetentionOK(), nil
	}

	t.Run("execute with json format", func(t *testing.T) {
		viper.Set("output-format", "json")

		output, err := captureStdout(t, func() error {
			cmd := ListRetentionRulesCommand()
			cmd.SetArgs([]string{"--project-name", "my-project"})
			return cmd.Execute()
		})

		require.NoError(t, err)
		assert.Contains(t, output, `"algorithm": "or"`)
		assert.Contains(t, output, `"latestPushedK": 5`)
		assert.NotContains(t, output, `"Payload":`)
	})

	t.Run("execute with yaml format", func(t *testing.T) {
		viper.Set("output-format", "yaml")

		output, err := captureStdout(t, func() error {
			cmd := ListRetentionRulesCommand()
			cmd.SetArgs([]string{"--project-name", "my-project"})
			return cmd.Execute()
		})

		require.NoError(t, err)
		assert.Contains(t, output, "algorithm: or")
		assert.Contains(t, output, "latestPushedK: 5")
	})

	t.Run("execute with csv format emits one row per rule preserving params", func(t *testing.T) {
		viper.Set("output-format", "csv")

		output, err := captureStdout(t, func() error {
			cmd := ListRetentionRulesCommand()
			cmd.SetArgs([]string{"--project-name", "my-project"})
			return cmd.Execute()
		})

		require.NoError(t, err)
		records, parseErr := csv.NewReader(strings.NewReader(output)).ReadAll()
		require.NoError(t, parseErr)
		require.Len(t, records, 3)
		assert.Equal(t, []string{
			"policy_id", "algorithm", "id", "priority", "disabled",
			"action", "template", "params", "scope_selectors", "tag_selectors",
		}, records[0])
		assert.Equal(t, []string{"42", "or", "101", "1", "false", "retain", "always", "", "", ""}, records[1])
		assert.Equal(t, []string{
			"42", "or", "102", "2", "true", "retain", "latestPushedK",
			`{"latestPushedK":5}`,
			`{"repository":[{"decoration":"repoMatches","kind":"doublestar","pattern":"**"}]}`,
			`[{"decoration":"matches","kind":"doublestar","pattern":"v*"}]`,
		}, records[2])
	})

	t.Run("execute with invalid format returns error", func(t *testing.T) {
		viper.Set("output-format", "invalid")

		cmd := ListRetentionRulesCommand()
		cmd.SetArgs([]string{"--project-name", "my-project"})
		err := cmd.Execute()

		require.Error(t, err)
		assert.Contains(t, err.Error(), "unable to output in the specified 'invalid' format")
	})
}

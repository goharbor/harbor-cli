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
//go:build e2e

package e2e

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// webhookPolicy is the subset of Harbor's webhook policy the tests need.
type webhookPolicy struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
	Targets     []struct {
		Address        string `json:"address"`
		AuthHeader     string `json:"auth_header"`
		PayloadFormat  string `json:"payload_format"`
		SkipCertVerify bool   `json:"skip_cert_verify"`
	} `json:"targets"`
}

func webhookPoliciesPath(project string) string {
	return "/api/v2.0/projects/" + url.PathEscape(project) + "/webhook/policies"
}

// createWebhookPolicy adds policy to project, registers its removal with
// t.Cleanup and returns its ID.
func createWebhookPolicy(t *testing.T, project string, policy map[string]any) int64 {
	t.Helper()

	doJSON(t, http.MethodPost, webhookPoliciesPath(project), policy, nil)

	var policies []webhookPolicy
	doJSON(t, http.MethodGet, webhookPoliciesPath(project), nil, &policies)
	for _, p := range policies {
		if p.Name == policy["name"] {
			t.Cleanup(func() {
				doJSON(t, http.MethodDelete, fmt.Sprintf("%s/%d", webhookPoliciesPath(project), p.ID), nil, nil)
			})
			return p.ID
		}
	}
	t.Fatalf("webhook policy %v not found in project %s", policy["name"], project)
	return 0
}

// Harbor replaces the whole policy on update, so a non-interactive edit must
// keep the fields that were not given as flags.
func Test_WebhookEdit_KeepsFieldsNotPassed(t *testing.T) {
	loginAndReload(t)

	project := fmt.Sprintf("e2e-1253-%d", time.Now().UnixNano())
	createProject(t, project)
	id := createWebhookPolicy(t, project, map[string]any{
		"name":        "e2e-hook",
		"description": "keep me",
		"enabled":     false,
		"event_types": []string{"PUSH_ARTIFACT"},
		"targets": []map[string]any{{
			"type":             "http",
			"address":          "https://example.com/hook",
			"auth_header":      "Bearer secret",
			"payload_format":   "CloudEvents",
			"skip_cert_verify": true,
		}},
	})

	require.NoError(t, harbor(t, "webhook", "edit",
		"--project", project,
		"--webhook-id", strconv.FormatInt(id, 10),
		"--notify-type", "http",
		"--event-type", "PUSH_ARTIFACT",
		"--endpoint-url", "https://example.com/new",
	))

	var got webhookPolicy
	doJSON(t, http.MethodGet, fmt.Sprintf("%s/%d", webhookPoliciesPath(project), id), nil, &got)

	assert.Equal(t, "e2e-hook", got.Name)
	assert.Equal(t, "keep me", got.Description)
	assert.False(t, got.Enabled)
	require.Len(t, got.Targets, 1)
	assert.Equal(t, "https://example.com/new", got.Targets[0].Address)
	assert.Equal(t, "Bearer secret", got.Targets[0].AuthHeader)
	assert.Equal(t, "CloudEvents", got.Targets[0].PayloadFormat)
	assert.True(t, got.Targets[0].SkipCertVerify)
}

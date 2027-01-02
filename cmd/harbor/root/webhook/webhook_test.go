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
package webhook

import (
	"bytes"
	"errors"
	"testing"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	webhookcreate "github.com/goharbor/harbor-cli/pkg/views/webhook/create"
	webhookedit "github.com/goharbor/harbor-cli/pkg/views/webhook/edit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateWebhookCmd_AcceptsAndNormalizesEndpointURL(t *testing.T) {
	originalCreateWebhook := createWebhook
	t.Cleanup(func() {
		createWebhook = originalCreateWebhook
	})

	createWebhook = func(opts *webhookcreate.CreateView) error {
		assert.Equal(t, "https://example.com/webhook", opts.EndpointURL)
		return nil
	}

	cmd := CreateWebhookCmd()

	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{
		"my-webhook",
		"--project", "my-project",
		"--notify-type", "http",
		"--event-type", "PUSH_ARTIFACT",
		"--endpoint-url", "example.com/webhook",
	})

	err := cmd.Execute()
	require.NoError(t, err)
}

func TestEditWebhookCmd_AcceptsAndNormalizesEndpointURL(t *testing.T) {
	originalUpdateWebhook := updateWebhook
	originalGetWebhook := getWebhook
	t.Cleanup(func() {
		updateWebhook = originalUpdateWebhook
		getWebhook = originalGetWebhook
	})

	getWebhook = func(string, int64) (models.WebhookPolicy, error) {
		return models.WebhookPolicy{}, nil
	}

	updateWebhook = func(opts *webhookedit.EditView) error {
		assert.Equal(t, "https://example.com/webhook", opts.EndpointURL)
		return nil
	}

	cmd := EditWebhookCmd()

	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{
		"--project", "my-project",
		"--webhook-id", "1",
		"--notify-type", "http",
		"--event-type", "PUSH_ARTIFACT",
		"--endpoint-url", "example.com/webhook",
	})

	err := cmd.Execute()
	require.NoError(t, err)
}

func TestEditWebhookCmd_InvalidEndpointURLReturnsValidationError(t *testing.T) {
	cmd := EditWebhookCmd()

	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{
		"--project", "my-project",
		"--webhook-id", "1",
		"--notify-type", "http",
		"--event-type", "PUSH_ARTIFACT",
		"--endpoint-url", "http://",
	})

	err := cmd.Execute()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "URL must contain a valid host")
}

// existingPolicy is the stored webhook the edit tests start from.
var existingPolicy = models.WebhookPolicy{
	ID:          1,
	Name:        "hook",
	Description: "keep me",
	Enabled:     false,
	EventTypes:  []string{"PUSH_ARTIFACT"},
	Targets: []*models.WebhookTargetObject{{
		Address:        "https://example.com/hook",
		AuthHeader:     "Bearer secret",
		PayloadFormat:  "CloudEvents",
		SkipCertVerify: true,
		Type:           "http",
	}},
}

// stubEditWebhook makes getWebhook return existing and returns the view that
// updateWebhook was called with.
func stubEditWebhook(t *testing.T, existing models.WebhookPolicy) *webhookedit.EditView {
	t.Helper()

	originalGetWebhook, originalUpdateWebhook := getWebhook, updateWebhook
	t.Cleanup(func() {
		getWebhook, updateWebhook = originalGetWebhook, originalUpdateWebhook
	})

	sent := &webhookedit.EditView{}
	getWebhook = func(string, int64) (models.WebhookPolicy, error) {
		return existing, nil
	}
	updateWebhook = func(opts *webhookedit.EditView) error {
		*sent = *opts
		return nil
	}
	return sent
}

func runEditWebhookCmd(t *testing.T, args ...string) error {
	t.Helper()

	cmd := EditWebhookCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs(args)
	return cmd.Execute()
}

// editFlags are the flags the non-interactive edit requires.
func editFlags(notifyType string) []string {
	return []string{
		"--project", "my-project",
		"--webhook-id", "1",
		"--notify-type", notifyType,
		"--event-type", "PUSH_ARTIFACT",
		"--endpoint-url", "https://example.com/new",
	}
}

func TestEditWebhookCmd_KeepsFieldsNotPassed(t *testing.T) {
	sent := stubEditWebhook(t, existingPolicy)

	require.NoError(t, runEditWebhookCmd(t, editFlags("http")...))

	assert.Equal(t, "https://example.com/new", sent.EndpointURL)
	assert.Equal(t, "hook", sent.Name)
	assert.Equal(t, "keep me", sent.Description)
	assert.False(t, sent.Enabled)
	assert.Equal(t, "Bearer secret", sent.AuthHeader)
	assert.Equal(t, "CloudEvents", sent.PayloadFormat)
	assert.False(t, sent.VerifyRemoteCertificate)
}

func TestEditWebhookCmd_FlagsOverrideExisting(t *testing.T) {
	sent := stubEditWebhook(t, existingPolicy)

	args := append(editFlags("http"),
		"--description", "new description",
		"--enabled=true",
		"--auth-header", "Bearer new",
		"--payload-format", "Default",
		"--verify-remote-certificate=true",
	)
	require.NoError(t, runEditWebhookCmd(t, args...))

	assert.Equal(t, "hook", sent.Name)
	assert.Equal(t, "new description", sent.Description)
	assert.True(t, sent.Enabled)
	assert.Equal(t, "Bearer new", sent.AuthHeader)
	assert.Equal(t, "Default", sent.PayloadFormat)
	assert.True(t, sent.VerifyRemoteCertificate)
}

func TestEditWebhookCmd_SlackDoesNotKeepPayloadFormat(t *testing.T) {
	sent := stubEditWebhook(t, existingPolicy)

	require.NoError(t, runEditWebhookCmd(t, editFlags("slack")...))

	assert.Empty(t, sent.PayloadFormat)
	assert.Equal(t, "keep me", sent.Description)
}

func TestEditWebhookCmd_ReturnsGetWebhookError(t *testing.T) {
	stubEditWebhook(t, existingPolicy)
	getWebhook = func(string, int64) (models.WebhookPolicy, error) {
		return models.WebhookPolicy{}, errors.New("webhook not found")
	}

	err := runEditWebhookCmd(t, editFlags("http")...)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "webhook not found")
}

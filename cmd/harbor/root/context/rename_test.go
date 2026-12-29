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
package context_test

import (
	"testing"

	"github.com/goharbor/harbor-cli/cmd/harbor/root"
	"github.com/goharbor/harbor-cli/pkg/utils"
	helpers "github.com/goharbor/harbor-cli/test/helper"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func renameTestConfig() *utils.HarborConfig {
	return &utils.HarborConfig{
		CurrentCredentialName: "alice@http://demo.goharbor.io",
		Credentials: []utils.Credential{
			{
				Name:          "alice@http://demo.goharbor.io",
				ServerAddress: "http://demo.goharbor.io",
				Username:      "alice",
				Password:      "Alice12345",
			},
			{
				Name:          "bob@http://demo.goharbor.io",
				ServerAddress: "http://demo.goharbor.io",
				Username:      "bob",
				Password:      "Bob12345",
			},
		},
	}
}

func setupRenameTest(t *testing.T) {
	t.Helper()
	tempDir := t.TempDir()
	data := helpers.Initialize(t, tempDir)
	t.Cleanup(func() { helpers.ConfigCleanup(t, data) })
	helpers.SetMockKeyring(t)
	require.NoError(t, utils.UpdateConfigFile(renameTestConfig()))
}

func runHarbor(t *testing.T, args ...string) error {
	t.Helper()
	rootCmd := root.RootCmd()
	rootCmd.SetArgs(args)
	return rootCmd.Execute()
}

func loadConfig(t *testing.T) *utils.HarborConfig {
	t.Helper()
	data, err := utils.GetCurrentHarborData()
	require.NoError(t, err)
	// Read the saved file independently of the in-memory configuration.
	disk := viper.New()
	disk.SetConfigFile(data.ConfigPath)
	disk.SetConfigType("yaml")
	require.NoError(t, disk.ReadInConfig())
	var config utils.HarborConfig
	require.NoError(t, disk.Unmarshal(&config))
	return &config
}

func credentialNames(config *utils.HarborConfig) []string {
	names := make([]string, 0, len(config.Credentials))
	for _, cred := range config.Credentials {
		names = append(names, cred.Name)
	}
	return names
}

func Test_ContextUpdateRename_CurrentFollowsNewName(t *testing.T) {
	setupRenameTest(t)

	require.NoError(t, runHarbor(t, "context", "update", "credentials.name", "work"))

	config := loadConfig(t)
	assert.Equal(t, "work", config.CurrentCredentialName)
	assert.ElementsMatch(t, []string{"work", "bob@http://demo.goharbor.io"}, credentialNames(config))
}

func Test_ContextUpdateRename_OtherContextKeepsCurrent(t *testing.T) {
	setupRenameTest(t)

	require.NoError(t, runHarbor(t, "context", "update", "credentials.name", "other", "--name", "bob@http://demo.goharbor.io"))

	config := loadConfig(t)
	assert.Equal(t, "alice@http://demo.goharbor.io", config.CurrentCredentialName)
	assert.ElementsMatch(t, []string{"alice@http://demo.goharbor.io", "other"}, credentialNames(config))
}

func Test_ContextUpdateRename_RejectsDuplicateName(t *testing.T) {
	setupRenameTest(t)

	err := runHarbor(t, "context", "update", "credentials.name", "bob@http://demo.goharbor.io")
	assert.Error(t, err)

	config := loadConfig(t)
	assert.Equal(t, "alice@http://demo.goharbor.io", config.CurrentCredentialName)
	assert.ElementsMatch(t, []string{"alice@http://demo.goharbor.io", "bob@http://demo.goharbor.io"}, credentialNames(config))
}

func Test_ContextUpdateRename_RejectsEmptyName(t *testing.T) {
	setupRenameTest(t)

	err := runHarbor(t, "context", "update", "credentials.name", "")
	assert.Error(t, err)

	config := loadConfig(t)
	assert.Equal(t, "alice@http://demo.goharbor.io", config.CurrentCredentialName)
	assert.ElementsMatch(t, []string{"alice@http://demo.goharbor.io", "bob@http://demo.goharbor.io"}, credentialNames(config))
}

func Test_ContextDeleteName_Rejected(t *testing.T) {
	setupRenameTest(t)

	err := runHarbor(t, "context", "delete", "credentials.name")
	assert.Error(t, err)

	config := loadConfig(t)
	assert.Equal(t, "alice@http://demo.goharbor.io", config.CurrentCredentialName)
	assert.ElementsMatch(t, []string{"alice@http://demo.goharbor.io", "bob@http://demo.goharbor.io"}, credentialNames(config))
}

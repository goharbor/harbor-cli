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
package create

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/registry"
	"github.com/goharbor/harbor-cli/pkg/utils"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type CreateView struct {
	ProjectName  string
	Public       bool
	RegistryID   string
	StorageLimit string
	ProxyCache   bool
}

func getRegistryList() (*registry.ListRegistriesOK, error) {
	credentialName := viper.GetString("current-credential-name")
	client, err := utils.GetClientByCredentialName(credentialName)
	if err != nil {
		log.Errorf("failed to initialize client: %v", err)
		return nil, err
	}
	ctx := context.Background()
	var response *registry.ListRegistriesOK
	response, err = client.Registry.ListRegistries(ctx, &registry.ListRegistriesParams{})
	if err != nil {
		return nil, err
	}

	return response, nil
}

func buildRegistrySelectOptions(registries *registry.ListRegistriesOK) []huh.Option[string] {
	options := make([]huh.Option[string], 0)
	if registries == nil {
		return options
	}
	for _, reg := range registries.Payload {
		if reg == nil {
			continue
		}
		regID := fmt.Sprintf("%d", reg.ID)
		label := fmt.Sprintf("%s (%s)", reg.Name, reg.URL)
		options = append(options, huh.NewOption(label, regID))
	}
	return options
}

func loadRegistrySelectOptions(fetch func() (*registry.ListRegistriesOK, error)) ([]huh.Option[string], error) {
	registries, err := fetch()
	if err != nil {
		log.Warnf("failed to load registries: %v", err)
		return make([]huh.Option[string], 0), err
	}
	return buildRegistrySelectOptions(registries), nil
}

func validateProxyCacheSelection(createView *CreateView, regErr error) error {
	if createView == nil {
		return errors.New("project view cannot be nil")
	}
	if !createView.ProxyCache {
		return nil
	}
	trimmedID := strings.TrimSpace(createView.RegistryID)
	if trimmedID == "" {
		if regErr != nil {
			return fmt.Errorf("cannot create proxy cache project without registry list: %w", regErr)
		}
		return errors.New("proxy cache selected, but no registries are available")
	}
	id, err := strconv.ParseInt(trimmedID, 10, 64)
	if err != nil || id <= 0 {
		return errors.New("registry ID must be a positive integer")
	}
	return nil
}

func CreateProjectView(createView *CreateView) error {
	if createView == nil {
		return errors.New("project view cannot be nil")
	}
	theme := huh.ThemeCharm()
	registrySelectOptions, regErr := loadRegistrySelectOptions(getRegistryList)

	err := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Project Name").
				Value(&createView.ProjectName).
				Validate(func(str string) error {
					if strings.TrimSpace(str) == "" {
						return errors.New("project name cannot be empty or only spaces")
					}
					if isValid := utils.ValidateProjectName(str); !isValid {
						return errors.New("please enter correct project name format")
					}
					return nil
				}),
			huh.NewConfirm().
				Title("Public").
				Value(&createView.Public).
				Affirmative("yes").
				Negative("no"),
			huh.NewInput().
				Title("Storage Limit").
				Value(&createView.StorageLimit).
				Validate(func(str string) error {
					if strings.TrimSpace(str) == "" {
						return errors.New("storage limit cannot be empty or only spaces")
					}
					if err := utils.ValidateStorageLimit(str); err != nil {
						return err
					}
					return nil
				}),

			huh.NewConfirm().
				Title("Proxy Cache").
				Value(&createView.ProxyCache).
				Affirmative("yes").
				Negative("no"),
		),
		huh.NewGroup(
			huh.NewSelect[string]().
				Validate(func(str string) error {
					if createView.ProxyCache && str == "" {
						return errors.New("registry ID cannot be empty")
					}
					return nil
				}).
				Description("Select a registry to reference when creating the proxy cache project").
				Title("Registry ID").
				Value(&createView.RegistryID).
				Options(registrySelectOptions...),
		).WithHideFunc(func() bool {
			return !createView.ProxyCache || len(registrySelectOptions) == 0
		}),
	).WithTheme(theme).Run()

	if err != nil {
		return err
	}
	return validateProxyCacheSelection(createView, regErr)
}

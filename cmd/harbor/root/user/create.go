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
package user

import (
	"fmt"
	"net/mail"
	"strings"

	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/utils"

	"github.com/goharbor/harbor-cli/pkg/views/user/create"
	"github.com/spf13/cobra"
)

var createUserAPI = api.CreateUser

func UserCreateCmd() *cobra.Command {
	var opts create.CreateView

	cmd := &cobra.Command{
		Use:   "create",
		Short: "create user",
		Args:  cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error

			if opts.Email != "" {
				addr, err := mail.ParseAddress(opts.Email)
				if err != nil || addr.Address != opts.Email {
					return fmt.Errorf("invalid email format: %q", opts.Email)
				}
			}
			if err := utils.ValidateComment(opts.Comment); err != nil {
				return err
			}
			createView := &create.CreateView{
				Email:    opts.Email,
				Realname: opts.Realname,
				Comment:  opts.Comment,
				Password: opts.Password,
				Username: opts.Username,
			}

			if opts.Email != "" && opts.Realname != "" && opts.Password != "" && opts.Username != "" {
				err = createUserAPI(opts)
			} else {
				err = createUserView(createView)
			}

			// Check if the error is due to unauthorized access.

			if err != nil {
				if isUnauthorizedError(err) {
					return fmt.Errorf("permission denied: Admin privileges are required to execute this command.")
				} else {
					return fmt.Errorf("failed to create user: %v", err)
				}
			}
			return nil
		},
	}

	flags := cmd.Flags()
	flags.StringVarP(&opts.Email, "email", "", "", "Email")
	flags.StringVarP(&opts.Realname, "realname", "", "", "Realname")
	flags.StringVarP(&opts.Comment, "comment", "", "", "Comment (optional)")
	flags.StringVarP(&opts.Password, "password", "", "", "Password")
	flags.StringVarP(&opts.Username, "username", "", "", "Username")

	return cmd
}

func createUserView(createView *create.CreateView) error {
	create.CreateUserView(createView)
	return api.CreateUser(*createView)
}

func isUnauthorizedError(err error) bool {
	return strings.Contains(err.Error(), "403")
}

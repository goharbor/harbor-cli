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
	"errors"
	"fmt"
	"os"

	"github.com/goharbor/harbor-cli/pkg/api"
	"github.com/goharbor/harbor-cli/pkg/prompt"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/goharbor/harbor-cli/pkg/views/password/reset"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var readPassword = term.ReadPassword

const passwordForbiddenMsg = "Permission denied: Admin privileges are required to execute this command."

func UserPasswordChangeCmd() *cobra.Command {
	var passwordStdin bool
	var userID int64

	cmd := &cobra.Command{
		Use:   "password",
		Short: "Reset user password by name or id",
		Long:  "Allows admin to reset the password for a specified user or select interactively if no username is provided.",
		Args:  cobra.MinimumNArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			var userId int64
			var err error
			log.SetOutput(cmd.OutOrStderr())

			// Resolve user ID: flag > positional arg > interactive prompt
			if userID != 0 {
				exists, err := api.UserExists(userID)
				if err != nil {
					if isUnauthorizedError(err) {
						return errors.New(passwordForbiddenMsg)
					}
					return fmt.Errorf("failed to get user id for '%d': %w", userID, err)
				}
				if !exists {
					return fmt.Errorf("failed to get user id for '%d': user %d %w", userID, userID, api.ErrUserNotFound)
				}
				userId = userID
			} else if len(args) > 0 {
				userId, err = api.GetUsersIdByName(args[0])
				if err != nil {
					return fmt.Errorf("failed to get user id for '%s': %v", args[0], err)
				}
				if userId == 0 {
					return fmt.Errorf("User with name '%s' not found", args[0])
				}
			} else {
				userId, err = prompt.GetUserIdFromUser()
				if err != nil {
					return fmt.Errorf("failed to get user id: %v", err)
				}
			}

			var opts reset.PasswordChangeView

			if passwordStdin {
				fmt.Println("New Password: ")
				passwordBytes, err := readPassword(int(os.Stdin.Fd())) // #nosec G115 - fd fits in int on all supported platforms
				if err != nil {
					return fmt.Errorf("failed to read password from stdin: %v", err)
				}
				fmt.Println("Confirm Password: ")
				confirmBytes, err := readPassword(int(os.Stdin.Fd())) // #nosec G115 - fd fits in int on all supported platforms
				if err != nil {
					return fmt.Errorf("failed to read confirmation password from stdin: %v", err)
				}
				if string(passwordBytes) != string(confirmBytes) {
					return fmt.Errorf("passwords do not match")
				}
				opts.NewPassword = string(passwordBytes)
				if err := utils.ValidatePassword(opts.NewPassword); err != nil {
					return err
				}
			} else {
				resetView := &reset.PasswordChangeView{}
				reset.ChangePasswordView(resetView)
				opts = *resetView
			}

			err = api.ResetPassword(userId, opts)
			if err != nil {
				if isUnauthorizedError(err) {
					return errors.New(passwordForbiddenMsg)
				}
				return fmt.Errorf("failed to reset user password: %v", err)
			}
			return nil
		},
	}

	flags := cmd.Flags()
	flags.BoolVar(&passwordStdin, "password-stdin", false, "Take the password from stdin")
	flags.Int64Var(&userID, "user-id", 0, "User ID for non-interactive mode")

	return cmd
}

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

package api

import (
	"errors"
	"fmt"
	"sync"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/member"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/goharbor/harbor-cli/pkg/views/member/create"
)

// Function variables for testing - these can be swapped in tests
var (
	listMembersFunc    = ListMembers
	listAllMembersFunc = listAllMembers
	deleteMemberFunc   = DeleteMember
)

// View a Member in a project
func ListMember(opts ListMemberOptions) (*member.ListProjectMembersOK, error) {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return nil, err
	}

	response, err := client.Member.ListProjectMembers(
		ctx,
		&member.ListProjectMembersParams{
			XIsResourceName: &opts.XIsResourceName,
			ProjectNameOrID: opts.ProjectNameOrID,
			Entityname:      &opts.EntityName,
			Page:            &opts.Page,
			PageSize:        &opts.PageSize,
		},
	)
	if err != nil {
		return nil, err
	}
	return response, nil
}

// List Members in project
func ListMembers(projectNameOrID, memberName string, isName bool) (*member.ListProjectMembersOK, error) {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return nil, err
	}
	response, err := client.Member.ListProjectMembers(
		ctx,
		&member.ListProjectMembersParams{ProjectNameOrID: projectNameOrID, XIsResourceName: &isName, Entityname: &memberName},
	)
	if err != nil {
		return nil, err
	}
	return response, nil
}

// Used to create a Project Member
func CreateMember(opts create.CreateView) error {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return err
	}
	response, err := client.Member.CreateProjectMember(
		ctx, &member.CreateProjectMemberParams{
			XIsResourceName: &opts.XIsResourceID,
			ProjectMember: &models.ProjectMember{
				RoleID:      int64(opts.RoleID + 1),
				MemberUser:  opts.MemberUser,
				MemberGroup: opts.MemberGroup,
			},
			ProjectNameOrID: opts.ProjectName,
		},
	)
	if err != nil {
		return err
	}

	if response != nil {
		fmt.Println("Member created successfully")
	}

	return nil
}

// listAllMembers collects every page before deletion can change page offsets.
func listAllMembers(projectNameOrID, memberName string, isName bool) (*member.ListProjectMembersOK, error) {
	pageSize := utils.MaxPageSize
	result := &member.ListProjectMembersOK{}
	for page := int64(1); ; page++ {
		response, err := ListMember(ListMemberOptions{
			ProjectNameOrID: projectNameOrID,
			EntityName:      memberName,
			XIsResourceName: isName,
			Page:            page,
			PageSize:        pageSize,
		})
		if err != nil {
			return nil, err
		}
		result.Payload = append(result.Payload, response.Payload...)
		if int64(len(response.Payload)) < pageSize {
			result.XTotalCount = int64(len(result.Payload))
			return result, nil
		}
	}
}

func DeleteAllMember(projectName string, xIsResourceName bool) error {
	var wg sync.WaitGroup

	response, err := listAllMembersFunc(projectName, "", true)
	if err != nil {
		return fmt.Errorf("failed to list members: %w", err)
	}

	length := len(response.Payload)
	if length < 1 {
		fmt.Println("No members found in project")
		return fmt.Errorf("no members found in project %s", projectName)
	}

	errChan := make(chan error, length)
	memberIDs := make(chan int64)
	const maxConcurrentDeletes = 5

	for range min(length, maxConcurrentDeletes) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for memberID := range memberIDs {
				if err := deleteMemberFunc(projectName, memberID, xIsResourceName); err != nil {
					errChan <- err
				}
			}
		}()
	}
	for _, member := range response.Payload {
		memberIDs <- member.ID
	}
	close(memberIDs)

	// Wait for all goroutines to finish then close the channel
	go func() {
		wg.Wait()
		close(errChan)
	}()

	// Collect errors from deletions
	var errs []error
	for err := range errChan {
		if err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("failed to delete %d member(s): %w", len(errs), errors.Join(errs...))
	}

	return nil
}

func DeleteMember(projectName string, memberID int64, xIsResourceName bool) error {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return err
	}
	_, err = client.Member.DeleteProjectMember(
		ctx,
		&member.DeleteProjectMemberParams{ProjectNameOrID: projectName, Mid: memberID, XIsResourceName: &xIsResourceName},
	)
	if err != nil {
		return err
	}

	fmt.Println("Member deleted successfully")
	return nil
}

func DeleteMemberByUsername(projectName string, username string, xIsResourceName bool) error {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return err
	}

	members, err := ListMembers(projectName, username, true)
	if err != nil {
		return err
	}

	var memberID int64
	for _, m := range members.Payload {
		if m.EntityName == username {
			memberID = m.ID
			break
		}
	}

	if memberID == 0 {
		return fmt.Errorf("member with username '%s' not found in project '%s'", username, projectName)
	}

	_, err = client.Member.DeleteProjectMember(ctx, &member.DeleteProjectMemberParams{ProjectNameOrID: projectName, Mid: memberID, XIsResourceName: &xIsResourceName})
	if err != nil {
		return err
	}

	fmt.Println("Member deleted successfully")
	return nil
}

// GetMemberIDByName returns the membership ID of the member named memberName
// in the project. The member API addresses memberships by this ID, which is
// not the user's or group's ID.
func GetMemberIDByName(projectNameOrID, memberName string, isName bool) (int64, error) {
	members, err := listMembersFunc(projectNameOrID, memberName, isName)
	if err != nil {
		return 0, err
	}

	for _, m := range members.Payload {
		if m.EntityName == memberName {
			return m.ID, nil
		}
	}

	return 0, fmt.Errorf("member '%s' not found in project '%s'", memberName, projectNameOrID)
}

func UpdateMember(opts UpdateMemberOptions) error {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return err
	}
	_, err = client.Member.UpdateProjectMember(
		ctx,
		&member.UpdateProjectMemberParams{
			XIsResourceName: &opts.XIsResourceName,
			ProjectNameOrID: opts.ProjectNameOrID,
			Mid:             opts.ID,
			Role:            opts.RoleID,
		},
	)
	if err != nil {
		return err
	}

	fmt.Println("Member role updated successfully")

	return nil
}

func GetMember(opts GetMemberOptions) (*member.GetProjectMemberOK, error) {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return nil, err
	}
	response, err := client.Member.GetProjectMember(
		ctx,
		&member.GetProjectMemberParams{ProjectNameOrID: opts.ProjectNameOrID, Mid: opts.ID, XIsResourceName: &opts.XIsResourceName},
	)
	if err != nil {
		return nil, err
	}

	return response, nil
}

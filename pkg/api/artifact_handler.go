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
	"fmt"

	"log/slog"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/artifact"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/scan"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/utils"
)

// DeleteArtifact handles the deletion of an artifact.
func DeleteArtifact(projectName, repoName, reference string) error {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return err
	}

	_, err = client.Artifact.DeleteArtifact(ctx, &artifact.DeleteArtifactParams{
		ProjectName:    projectName,
		RepositoryName: encodeRepoName(repoName),
		Reference:      reference,
	})
	if err != nil {
		slog.Error("Failed to delete artifact", "error", err)
		return err
	}

	fmt.Printf("Artifact deleted successfully: %s/%s@%s\n", projectName, repoName, reference)
	return nil
}

// InfoArtifact retrieves information about a specific artifact.
func ViewArtifact(projectName, repoName, reference string, withLabels bool) (*artifact.GetArtifactOK, error) {
	ctx, client, err := utils.ContextWithClient()
	var response = &artifact.GetArtifactOK{}
	if err != nil {
		return response, err
	}

	response, err = client.Artifact.GetArtifact(ctx, &artifact.GetArtifactParams{
		ProjectName:    projectName,
		RepositoryName: encodeRepoName(repoName),
		Reference:      reference,
		WithLabel:      &withLabels,
	})

	if err != nil {
		return response, err
	}

	return response, nil
}

// RunListArtifact lists all artifacts in a repository.
func ListArtifact(projectName, repoName string, opts ...ListFlags) (artifact.ListArtifactsOK, error) {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return artifact.ListArtifactsOK{}, err
	}

	var listFlags ListFlags
	if len(opts) > 0 {
		listFlags = opts[0]
	}
	response, err := client.Artifact.ListArtifacts(ctx, &artifact.ListArtifactsParams{
		ProjectName:    projectName,
		RepositoryName: encodeRepoName(repoName),
		Page:           &listFlags.Page,
		PageSize:       &listFlags.PageSize,
		Q:              &listFlags.Q,
		Sort:           &listFlags.Sort,
	})
	if err != nil {
		return artifact.ListArtifactsOK{}, err
	}

	return *response, nil
}

// StartScanArtifact initiates a scan on a specific artifact.
func StartScanArtifact(projectName, repoName, reference string) error {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return err
	}

	_, err = client.Scan.ScanArtifact(ctx, &scan.ScanArtifactParams{
		ProjectName:    projectName,
		RepositoryName: encodeRepoName(repoName),
		Reference:      reference,
	})
	if err != nil {
		slog.Error("Failed to start scan", "error", err)
		return err
	}

	fmt.Printf("Scan started successfully: %s/%s@%s\n", projectName, repoName, reference)
	return nil
}

// StopScanArtifact stops a scan on a specific artifact.
func StopScanArtifact(projectName, repoName, reference string) error {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return err
	}

	_, err = client.Scan.StopScanArtifact(ctx, &scan.StopScanArtifactParams{
		ProjectName:    projectName,
		RepositoryName: encodeRepoName(repoName),
		Reference:      reference,
	})
	if err != nil {
		slog.Error("Failed to stop scan", "error", err)
		return err
	}

	fmt.Printf("Scan stopped successfully: %s/%s@%s\n", projectName, repoName, reference)
	return nil
}

// DeleteTag deletes a tag from a specific artifact.
func DeleteTag(projectName, repoName, reference, tag string) error {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return err
	}

	_, err = client.Artifact.DeleteTag(ctx, &artifact.DeleteTagParams{
		ProjectName:    projectName,
		RepositoryName: encodeRepoName(repoName),
		Reference:      reference,
		TagName:        tag,
	})
	if err != nil {
		slog.Error("Failed to delete tag", "error", err)
		return err
	}

	fmt.Printf("Tag deleted successfully: %s/%s@%s:%s\n", projectName, repoName, reference, tag)
	return nil
}

// ListTags lists all tags of a specific artifact.
func ListTags(projectName, repoName, reference string) (*artifact.ListTagsOK, error) {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return &artifact.ListTagsOK{}, err
	}

	pageSize := int64(100)
	allTags := &artifact.ListTagsOK{}
	for page := int64(1); ; page++ {
		resp, err := client.Artifact.ListTags(ctx, &artifact.ListTagsParams{
			ProjectName:    projectName,
			RepositoryName: encodeRepoName(repoName),
			Reference:      reference,
			Page:           &page,
			PageSize:       &pageSize,
		})
		if err != nil {
			slog.Error("Failed to list tags", "error", err)
			return &artifact.ListTagsOK{}, err
		}

		allTags.Payload = append(allTags.Payload, resp.Payload...)
		allTags.XTotalCount = resp.XTotalCount
		if int64(len(resp.Payload)) < pageSize {
			return allTags, nil
		}
	}
}

// CreateTag creates a tag for a specific artifact.
func CreateTag(projectName, repoName, reference, tagName string) error {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return err
	}
	_, err = client.Artifact.CreateTag(ctx, &artifact.CreateTagParams{
		ProjectName:    projectName,
		RepositoryName: encodeRepoName(repoName),
		Reference:      reference,
		Tag: &models.Tag{
			Name: tagName,
		},
	})
	if err != nil {
		slog.Error("Failed to create tag", "error", err)
		return err
	}
	fmt.Printf("Tag created successfully: %s/%s@%s:%s\n", projectName, repoName, reference, tagName)
	return nil
}

// AddLabelArtifact put label on a specific artifact.
func AddLabelArtifact(projectName, repoName, reference string, label *models.Label) (*artifact.AddLabelOK, error) {
	ctx, client, err := utils.ContextWithClient()
	var response = &artifact.AddLabelOK{}
	if err != nil {
		return response, err
	}

	response, err = client.Artifact.AddLabel(ctx, &artifact.AddLabelParams{
		ProjectName:    projectName,
		RepositoryName: encodeRepoName(repoName),
		Reference:      reference,
		Label:          label,
	})

	if err != nil {
		slog.Error("Failed to set label on artifact", "error", err)
		return response, err
	}

	return response, nil
}

// LabelArtifact delete a label from a specific artifact.
func RemoveLabelArtifact(projectName, repoName, reference string, labelID int64) (*artifact.RemoveLabelOK, error) {
	ctx, client, err := utils.ContextWithClient()
	var response = &artifact.RemoveLabelOK{}
	if err != nil {
		return response, err
	}

	response, err = client.Artifact.RemoveLabel(ctx, &artifact.RemoveLabelParams{
		ProjectName:    projectName,
		RepositoryName: encodeRepoName(repoName),
		Reference:      reference,
		LabelID:        labelID,
	})

	if err != nil {
		slog.Error("Failed to remove label on artifact", "error", err)
		return response, err
	}

	return response, nil
}

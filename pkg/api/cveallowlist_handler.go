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
	"strings"
	"time"

	"github.com/goharbor/go-client/pkg/sdk/v2.0/client/system_cve_allowlist"
	"github.com/goharbor/go-client/pkg/sdk/v2.0/models"
	"github.com/goharbor/harbor-cli/pkg/utils"
	"github.com/goharbor/harbor-cli/pkg/views/cveallowlist/update"
)

func ListSystemCve() (system_cve_allowlist.GetSystemCVEAllowlistOK, error) {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return system_cve_allowlist.GetSystemCVEAllowlistOK{}, err
	}

	response, err := client.SystemCVEAllowlist.GetSystemCVEAllowlist(ctx, &system_cve_allowlist.GetSystemCVEAllowlistParams{})
	if err != nil {
		return system_cve_allowlist.GetSystemCVEAllowlistOK{}, err
	}

	return *response, nil
}

// parseExpireDate accepts the YYYY-MM-DD format documented by --expiredate
// and the YYYY/MM/DD format used by the interactive form, and returns the
// date as a Unix timestamp at midnight UTC.
func parseExpireDate(date string) (int64, error) {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		var slashErr error
		t, slashErr = time.Parse("2006/01/02", date)
		if slashErr != nil {
			return 0, fmt.Errorf("invalid expiration date %q: use YYYY-MM-DD or YYYY/MM/DD", date)
		}
	}
	return t.Unix(), nil
}

// mergeAllowlistItems returns the existing allowlist items followed by the
// comma-separated CVE IDs in ids that are not already in the list. Blank IDs
// are skipped, since Harbor rejects empty and duplicate CVE IDs.
func mergeAllowlistItems(existing []*models.CVEAllowlistItem, ids string) []*models.CVEAllowlistItem {
	items := make([]*models.CVEAllowlistItem, 0, len(existing))
	seen := make(map[string]struct{}, len(existing))
	add := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		items = append(items, &models.CVEAllowlistItem{CVEID: id})
	}

	for _, item := range existing {
		if item != nil {
			add(item.CVEID)
		}
	}
	for _, id := range strings.Split(ids, ",") {
		add(id)
	}
	return items
}

// allowlistExpiry keeps the current expiry unless opts sets a new one. Harbor
// treats 0 as already expired, so a stored 0 is not carried over.
func allowlistExpiry(current *int64, opts update.UpdateView) (*int64, error) {
	if opts.IsExpire {
		expiresAt, err := parseExpireDate(opts.ExpireDate)
		if err != nil {
			return nil, err
		}
		return &expiresAt, nil
	}
	if current != nil && *current == 0 {
		current = nil
	}
	return current, nil
}

func UpdateSystemCve(opts update.UpdateView) error {
	ctx, client, err := utils.ContextWithClient()
	if err != nil {
		return err
	}

	// Harbor replaces the whole system allowlist on PUT, so carry over the
	// current items and expiry.
	current, err := ListSystemCve()
	if err != nil {
		return fmt.Errorf("failed to get the current CVE allowlist: %w", err)
	}
	allowlist := current.Payload
	if allowlist == nil {
		allowlist = &models.CVEAllowlist{}
	}
	expiresAt, err := allowlistExpiry(allowlist.ExpiresAt, opts)
	if err != nil {
		return err
	}
	items := mergeAllowlistItems(allowlist.Items, opts.CveId)

	response, err := client.SystemCVEAllowlist.PutSystemCVEAllowlist(ctx, &system_cve_allowlist.PutSystemCVEAllowlistParams{Allowlist: &models.CVEAllowlist{Items: items, ExpiresAt: expiresAt}})
	if err != nil {
		return err
	}

	if response != nil {
		fmt.Println("Cveallowlist added successfully")
	}
	return nil
}

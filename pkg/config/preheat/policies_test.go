// SPDX-License-Identifier: Apache-2.0

package config

import "testing"

func TestValidatePolicyFiltersRejectsDuplicateTypes(t *testing.T) {
	filters := []*PolicyFilter{
		{Type: "repository", Value: "library/app"},
		{Type: "repository", Value: "library/other"},
		{Type: "tag", Value: "latest"},
	}

	if err := validatePolicyFilters(filters); err == nil {
		t.Fatal("expected duplicate filter types to be rejected")
	}
}

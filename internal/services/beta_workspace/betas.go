// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_workspace

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// privacyBeta is the `anthropic-beta` value without which the API neither takes
// nor returns inference_data_privacy.
const privacyBeta = "efs-2026-10-01"

// betas are the `anthropic-beta` values of one request: privacyBeta, so that
// nobody has to write it, then the ones that the configuration lists.
func betas(listed customfield.List[types.String]) []string {
	values := []string{privacyBeta}
	for _, value := range customfield.Strings(listed) {
		if value != privacyBeta {
			values = append(values, value)
		}
	}
	return values
}

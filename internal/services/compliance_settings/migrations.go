// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package compliance_settings

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/choiceupgrade"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ resource.ResourceWithUpgradeState = (*ComplianceSettingsResource)(nil)

func (r *ComplianceSettingsResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{0: choiceupgrade.FromStrings("anthropic_compliance_settings")}
}

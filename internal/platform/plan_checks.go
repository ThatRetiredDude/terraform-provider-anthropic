// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform

import "github.com/anthropics/terraform-provider-anthropic/internal/plancheck"

// planChecks run after a type's own ModifyPlan, on every platform. A name that
// the provider has no type for is never looked up.
var planChecks = map[string]plancheck.Check{
	"anthropic_beta_claude_tag_slack_channel":   plancheck.ClaudeTagEnabledCleared,
	"anthropic_beta_claude_tag_slack_workspace": plancheck.ClaudeTagEnabledCleared,
	"anthropic_beta_deployment":                 plancheck.ScheduleWithoutBudget,
	"anthropic_beta_telemetry_destination":      plancheck.ContentExport,
	"anthropic_compliance_settings":             plancheck.ComplianceOff,
	"anthropic_telemetry_destination":           plancheck.ContentExport,
}

// platformPlanChecks run as well, on one platform only.
var platformPlanChecks = map[Platform]map[string]plancheck.Check{
	AWS: {
		"anthropic_beta_telemetry_destination": plancheck.WholeOrganization,
		"anthropic_telemetry_destination":      plancheck.WholeOrganization,
	},
}

// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_compliance_settings. Organization-level: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/compliance_settings/ -run TestAccComplianceSettings -v
//
// The write test also needs TF_ACC_COMPLIANCE_WRITE=1: an organization that
// inherits its Compliance Settings from a parent organization refuses every
// update, and the test turns the Compliance API on and back off.
package compliance_settings_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

// The singleton reads with no identifier, and the response's object form
// (`{"type": "enabled"}`) decodes into the object the configuration uses.
func TestAccComplianceSettings_dataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + `
data "anthropic_compliance_settings" "current" {}
`,
				Check: func(s *terraform.State) error {
					current, ok := s.RootModule().Resources["data.anthropic_compliance_settings.current"]
					if !ok {
						return fmt.Errorf("the data source is not in the state")
					}
					attributes := current.Primary.Attributes
					_, enabled := attributes["state.enabled.%"]
					_, disabled := attributes["state.disabled.%"]
					if enabled == disabled {
						return fmt.Errorf("state is not one of enabled and disabled: %v", attributes)
					}
					return nil
				},
			},
		},
	})
}

// `update` is the only write, mapped to upsert: creating the resource adopts
// the singleton, a change updates it in place, and destroy only stops
// managing it. The last step leaves the organization disabled.
func TestAccComplianceSettings_roundTrip(t *testing.T) {
	if os.Getenv("TF_ACC_COMPLIANCE_WRITE") == "" {
		t.Skip("set TF_ACC_COMPLIANCE_WRITE=1 to run: needs an organization that owns its Compliance Settings (no parent organization)")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: tacc.ProviderConfig(t) + complianceSettingsConfig("enabled"),
				Check:  resource.TestCheckResourceAttr("anthropic_compliance_settings.test", "state.enabled.%", "0"),
			},
			{
				Config: tacc.ProviderConfig(t) + complianceSettingsConfig("enabled"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				Config: tacc.ProviderConfig(t) + complianceSettingsConfig("disabled"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("anthropic_compliance_settings.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr("anthropic_compliance_settings.test", "state.disabled.%", "0"),
			},
		},
	})
}

func complianceSettingsConfig(state string) string {
	return `
resource "anthropic_compliance_settings" "test" {
  state = { ` + state + ` = {} }
}
`
}

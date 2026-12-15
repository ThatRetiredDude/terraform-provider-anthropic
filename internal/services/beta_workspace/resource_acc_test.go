// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_workspace and its two data sources.
// Organization-level: run with
//
//	TF_ACC=1 TF_ACC_ADMIN=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/beta_workspace/ -run TestAccBetaWorkspace -v
//
// Destroy archives the workspace, which is permanent.
//
// That run skips the two tests that set inference_data_privacy, because each
// needs something from Anthropic first:
//
//   - TestAccBetaWorkspace_externalStorage needs TF_ACC_EXTERNAL_STORAGE=1, an
//     organization that has External Storage enabled, and
//     TF_ACC_EXTERNAL_STORAGE_ID=<storage that is available or active>. On
//     platform = "aws" the id is the bucket's ARN.
//   - TestAccBetaWorkspace_humanReview needs TF_ACC_HUMAN_REVIEW=1 and an
//     organization that Anthropic has approved to turn human review off.
//
// Both need a login profile, or an API key that belongs to a user or a service
// account. An Admin API key gets a 403.
package beta_workspace_test

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	tacc "github.com/anthropics/terraform-provider-anthropic/internal/acctest"
)

const (
	workspaceAddr     = "anthropic_beta_workspace.test"
	workspaceDataAddr = "data.anthropic_beta_workspace.test"
	workspaceListAddr = "data.anthropic_beta_workspaces.test"

	// The API takes and returns inference_data_privacy only with this value.
	privacyBetas = `betas = ["efs-2026-10-01"]`
)

var (
	privacy = tfjsonpath.New("inference_data_privacy")
	listed  = tfjsonpath.New("items").AtSliceIndex(0)

	updatesInPlace = resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(workspaceAddr, plancheck.ResourceActionUpdate)},
	}
	nothingToPlan = resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
	}
)

// imports is an import under this configuration that reads all that state holds.
// It starts deletion_protection at its default and sends only the provider
// block's `betas`, because it has none of the resource's arguments.
func imports(config string) resource.TestStep {
	return resource.TestStep{
		Config:                  config,
		ResourceName:            workspaceAddr,
		ImportState:             true,
		ImportStateVerify:       true,
		ImportStateVerifyIgnore: []string{"deletion_protection", "betas"},
	}
}

// A workspace is created, reads back without drift and is found by both data
// sources. Its name and tags then change in one apply, which on
// platform = "aws" takes a request for the tags and one for the name. An import
// reads all that the create recorded. None of it needs a value in `betas`.
func TestAccBetaWorkspace_roundTrip(t *testing.T) {
	name := "tf-acc-bws-" + acctest.RandString(8)
	renamed := name + "-renamed"
	created := tacc.ProviderConfig(t) + workspaceConfig(name, "", `tags = { purpose = "acceptance-test", owner = "terraform" }`)
	updated := tacc.ProviderConfig(t) + workspaceConfig(renamed, "", `tags = { purpose = "acceptance-test-updated", team = "sdk" }`)
	sameID := statecheck.CompareValue(compare.ValuesSame())

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.AdminPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: created,
				ConfigStateChecks: append(dataSourcesAgree(),
					sameID.AddStateValue(workspaceAddr, tfjsonpath.New("id")),
					statecheck.ExpectKnownValue(workspaceDataAddr, tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(workspaceListAddr, listed.AtMapKey("name"), knownvalue.StringExact(name)),
				),
			},
			{Config: created, ConfigPlanChecks: nothingToPlan},
			{
				Config:           updated,
				ConfigPlanChecks: updatesInPlace,
				ConfigStateChecks: append(dataSourcesAgree(),
					sameID.AddStateValue(workspaceAddr, tfjsonpath.New("id")),
					statecheck.ExpectKnownValue(workspaceDataAddr, tfjsonpath.New("name"), knownvalue.StringExact(renamed)),
					statecheck.ExpectKnownValue(workspaceDataAddr, tfjsonpath.New("tags"), knownvalue.MapExact(map[string]knownvalue.Check{
						"purpose": knownvalue.StringExact("acceptance-test-updated"),
						"team":    knownvalue.StringExact("sdk"),
					})),
				),
			},
			{Config: updated, ConfigPlanChecks: nothingToPlan},
			imports(updated),
		},
	})
}

// A workspace starts with no External Storage. Storage is then attached in
// place, shows in both data sources and in an import, and stays attached when
// the configuration leaves the argument out again. Only `internal` detaches it.
//
// The test attaches transcripts storage, which leaves the storage `available`
// again after the run.
func TestAccBetaWorkspace_externalStorage(t *testing.T) {
	storage := tacc.ExternalStorageID(t)
	name := "tf-acc-bws-storage-" + acctest.RandString(8)
	config := func(transcripts string) string {
		if transcripts != "" {
			transcripts = `inference_data_privacy = { transcripts_storage = ` + transcripts + ` }`
		}
		return tacc.ProviderConfig(t) + workspaceConfig(name, privacyBetas, transcripts)
	}
	leftOut := config("")
	attached := config(`{ external = { external_storage_id = "` + storage + `" } }`)
	detached := config(`{ internal = {} }`)

	isInternal := knownvalue.ObjectExact(map[string]knownvalue.Check{
		"internal": knownvalue.ObjectExact(nil),
		"external": knownvalue.Null(),
	})
	isExternal := knownvalue.ObjectExact(map[string]knownvalue.Check{
		"internal": knownvalue.Null(),
		"external": knownvalue.ObjectExact(map[string]knownvalue.Check{"external_storage_id": knownvalue.StringExact(storage)}),
	})
	// The other storage member never moves.
	transcriptsStorage := func(want knownvalue.Check) []statecheck.StateCheck {
		return append(dataSourcesAgree(),
			statecheck.ExpectKnownValue(workspaceAddr, privacy.AtMapKey("transcripts_storage"), want),
			statecheck.ExpectKnownValue(workspaceAddr, privacy.AtMapKey("safeguards_storage"), isInternal),
		)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			tacc.AdminPreCheck(t)
			tacc.ExternalStoragePreCheck(t)
		},
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: leftOut, ConfigStateChecks: transcriptsStorage(isInternal)},
			{Config: attached, ConfigPlanChecks: updatesInPlace, ConfigStateChecks: transcriptsStorage(isExternal)},
			{Config: attached, ConfigPlanChecks: nothingToPlan},
			imports(betasOnProvider(attached)),
			{Config: leftOut, ConfigPlanChecks: nothingToPlan, ConfigStateChecks: transcriptsStorage(isExternal)},
			{Config: detached, ConfigPlanChecks: updatesInPlace, ConfigStateChecks: transcriptsStorage(isInternal)},
			{Config: detached, ConfigPlanChecks: nothingToPlan},
		},
	})
}

// A workspace is created with Anthropic's human review off, which shows in both
// data sources and in an import, and turns it back on in place.
func TestAccBetaWorkspace_humanReview(t *testing.T) {
	name := "tf-acc-bws-review-" + acctest.RandString(8)
	config := func(review string) string {
		return tacc.ProviderConfig(t) + workspaceConfig(name, privacyBetas, `inference_data_privacy = { human_review = { type = "`+review+`" } }`)
	}
	humanReview := func(want string) []statecheck.StateCheck {
		return append(dataSourcesAgree(),
			statecheck.ExpectKnownValue(workspaceAddr, privacy.AtMapKey("human_review").AtMapKey("type"), knownvalue.StringExact(want)),
		)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.HumanReviewPreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("disabled"), ConfigStateChecks: humanReview("disabled")},
			{Config: config("disabled"), ConfigPlanChecks: nothingToPlan},
			imports(betasOnProvider(config("disabled"))),
			{Config: config("enabled"), ConfigPlanChecks: updatesInPlace, ConfigStateChecks: humanReview("enabled")},
			{Config: config("enabled"), ConfigPlanChecks: nothingToPlan},
		},
	})
}

// workspaceConfig is a workspace with these further arguments, read by both data
// sources, all three with this `betas` argument if any. It turns deletion
// protection off, so that the harness can destroy what the test created.
func workspaceConfig(name, betas, arguments string) string {
	return `
resource "anthropic_beta_workspace" "test" {
  name                = "` + name + `"
  deletion_protection = false
  ` + betas + `
  ` + arguments + `
}

data "anthropic_beta_workspace" "test" {
  workspace_id = anthropic_beta_workspace.test.id
  ` + betas + `
}

data "anthropic_beta_workspaces" "test" {
  ids = [anthropic_beta_workspace.test.id]
  ` + betas + `
}
`
}

// betasOnProvider moves privacyBetas from the resource and the data sources of a
// configuration to its provider block.
func betasOnProvider(config string) string {
	return strings.Replace(strings.ReplaceAll(config, privacyBetas, ""), `provider "anthropic" {`, `provider "anthropic" {`+"\n  "+privacyBetas, 1)
}

// dataSourcesAgree checks that each data source reads the
// inference_data_privacy that the resource holds.
func dataSourcesAgree() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue(workspaceListAddr, tfjsonpath.New("items"), knownvalue.ListSizeExact(1)),
		statecheck.CompareValuePairs(workspaceAddr, privacy, workspaceDataAddr, privacy, compare.ValuesSame()),
		statecheck.CompareValuePairs(workspaceAddr, privacy, workspaceListAddr, listed.AtMapKey("inference_data_privacy"), compare.ValuesSame()),
	}
}

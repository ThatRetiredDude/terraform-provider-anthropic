// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Acceptance tests for anthropic_beta_external_storage and its two data sources.
// Organization-level: run with
//
//	TF_ACC=1 TF_ACC_EXTERNAL_STORAGE=1 TF_ACC_ORGANIZATION_ID=<scratch-org-uuid> ANTHROPIC_PROFILE=<org-admin-profile> go test ./internal/services/beta_external_storage/ -run TestAccExternalStorage -v
//
// On platform = "aws", AWS credentials and TF_ACC_PROVIDER_SETTINGS=<the body of
// a provider block on aws> replace the last two. The block has to pin
// aws_account_id, which rules out an API key. On platform = "google_cloud" the
// provider refuses these types, so the first plan fails.
//
// The organization must have External Storage enabled and be approved to keep
// data in its own AWS buckets, or the create fails with a 404 or a 400.
//
// A create activates the storage, which takes a real bucket, so
// TestAccExternalStorage_lifecycle also needs
// TF_ACC_EXTERNAL_STORAGE_BUCKET=<account_id>/<region>/<bucket_name>.
package beta_external_storage_test

import (
	"regexp"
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
	storageAddr     = "anthropic_beta_external_storage.test"
	storageDataAddr = "data.anthropic_beta_external_storage.test"
)

// failedChecks is the error of an apply whose storage the API refused to activate.
var failedChecks = regexp.MustCompile(`(?s)400 Bad Request.*Activating the storage failed`)

// Storage is created and activated, reads back without drift and is found by
// both data sources. Its name then changes in place, and removing the name from
// the configuration clears it. The test imports the storage by id and replaces it
// by naming another bucket, which does not exist and so fails its checks. It
// destroys that storage, and no longer finds either bucket.
func TestAccExternalStorage_lifecycle(t *testing.T) {
	account, region, bucket := tacc.ExternalStorageBucket(t)
	name := "tf-acc-estrg-" + acctest.RandString(8)
	renamed := name + "-renamed"
	other := tacc.ProviderConfig(t) + storageConfig(account, region, name, "")

	config := func(name string) string {
		return tacc.ProviderConfig(t) + storageConfig(account, region, bucket, name) + storageListed(storageAddr, bucket)
	}
	action := func(want plancheck.ResourceActionType) resource.ConfigPlanChecks {
		return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(storageAddr, want)}}
	}
	sameID := statecheck.CompareValue(compare.ValuesSame())
	id := tfjsonpath.New("id")
	displayName := func(addr string, want knownvalue.Check) statecheck.StateCheck {
		return statecheck.ExpectKnownValue(addr, tfjsonpath.New("display_name"), want)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.ExternalStoragePreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(name),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID.AddStateValue(storageAddr, id),
					statecheck.ExpectKnownValue(storageAddr, tfjsonpath.New("status"), knownvalue.ObjectExact(map[string]knownvalue.Check{
						"pending_configuration": knownvalue.Null(),
						"available":             knownvalue.NotNull(),
						"active":                knownvalue.Null(),
						"draining":              knownvalue.Null(),
					})),
					statecheck.ExpectKnownValue(storageAddr, tfjsonpath.New("user_profile_id"), knownvalue.Null()),
					displayName(storageDataAddr, knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue(storageDataAddr, tfjsonpath.New("provider_config").AtMapKey("aws"), knownvalue.ObjectExact(map[string]knownvalue.Check{
						"account_id":  knownvalue.StringExact(account),
						"bucket_name": knownvalue.StringExact(bucket),
						"region":      knownvalue.StringExact(region),
					})),
				},
				Check: resource.TestCheckOutput("listed", "true"),
			},
			{
				Config:           config(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
			},
			{
				Config:           config(renamed),
				ConfigPlanChecks: action(plancheck.ResourceActionUpdate),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID.AddStateValue(storageAddr, id),
					displayName(storageDataAddr, knownvalue.StringExact(renamed)),
				},
			},
			{
				Config:           config(""),
				ConfigPlanChecks: action(plancheck.ResourceActionUpdate),
				ConfigStateChecks: []statecheck.StateCheck{
					sameID.AddStateValue(storageAddr, id),
					displayName(storageAddr, knownvalue.Null()),
					displayName(storageDataAddr, knownvalue.Null()),
				},
			},
			{
				ResourceName:      storageAddr,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config:           other,
				ConfigPlanChecks: action(plancheck.ResourceActionReplace),
				ExpectError:      failedChecks,
			},
			{
				Config:  other,
				Destroy: true,
			},
			{
				// Not a CheckDestroy: that needs a client of its own, and only
				// the provider reaches whatever the run's provider block names.
				Config: tacc.ProviderConfig(t) + storageListed("", bucket, name),
				Check:  resource.TestCheckOutput("listed", "false"),
			},
		},
	})
}

// Storage for a bucket that does not exist fails its checks, which fails the
// apply. The storage stays registered and tainted: the next apply replaces it and
// fails the same way, and a destroy deletes it.
func TestAccExternalStorage_failedChecks(t *testing.T) {
	bucket := "tf-acc-estrg-" + acctest.RandString(8)
	// The account is one that AWS keeps for examples.
	config := tacc.ProviderConfig(t) + storageConfig("111122223333", "us-east-2", bucket, "")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { tacc.ExternalStoragePreCheck(t) },
		ProtoV6ProviderFactories: tacc.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      config,
				ExpectError: failedChecks,
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(storageAddr, plancheck.ResourceActionReplace),
				}},
				ExpectError: failedChecks,
			},
			{
				Config:  config,
				Destroy: true,
			},
			{
				Config: tacc.ProviderConfig(t) + storageListed("", bucket),
				Check:  resource.TestCheckOutput("listed", "false"),
			},
		},
	})
}

// storageConfig leaves display_name out when name is empty.
func storageConfig(account, region, bucket, name string) string {
	if name != "" {
		name = `display_name = "` + name + `"`
	}
	return `
resource "anthropic_beta_external_storage" "test" {
  ` + name + `
  provider_config = {
    aws = {
      account_id  = "` + account + `"
      bucket_name = "` + bucket + `"
      region      = "` + region + `"
    }
  }
}

data "anthropic_beta_external_storage" "test" {
  external_storage_id = anthropic_beta_external_storage.test.id
}
`
}

// storageListed outputs whether the organization has storage for any of these
// buckets, read after any change to dependsOn.
func storageListed(dependsOn string, buckets ...string) string {
	list := ""
	for _, bucket := range buckets {
		list += `"` + bucket + `", `
	}
	return `
data "anthropic_beta_external_storages" "all" {
  depends_on = [` + dependsOn + `]
}

output "listed" {
  value = length(setintersection([` + list + `], [
    for storage in data.anthropic_beta_external_storages.all.items : storage.provider_config.aws.bucket_name
    if storage.provider_config.aws != null
  ])) > 0
}
`
}

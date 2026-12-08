// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package deletionprotection_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_external_storage"
)

// Storage that is being removed reads status.draining.removal_started = true,
// and the schema gives that attribute a default of false. The default must never
// reach a plan: with nothing changed the plan is the prior state, and with
// another change the whole status is left for the API's answer to fill in.
func TestAPlanNeverSaysThatARemovalHasNotStarted(t *testing.T) {
	const bucket = `"provider_config":{"aws":{"account_id":"111122223333","bucket_name":"acme-safety-retention","region":"us-east-2"}}`
	h := newHarness(t, beta_external_storage.NewResource, nil)
	state := h.object(`{"id":"estrg_01","display_name":"old",` + bucket + `,"setup_template_version":"2",
		"status":{"draining":{"healthy":true,"last_checked_at":"2026-11-01T00:00:00Z","removal_started":true}},
		"created_at":"2026-10-01T00:00:00Z","updated_at":"2026-11-01T00:00:00Z"}`)

	unchanged := h.plan(state, h.object(`{"display_name":"old",`+bucket+`}`))
	failOn(t, "plan no change", unchanged.diags)
	if diffs, err := unchanged.state.Diff(state); err != nil || len(diffs) != 0 {
		t.Errorf("a plan with nothing to change differs from state: %v %v", diffs, err)
	}

	renamed := h.plan(state, h.object(`{"display_name":"new",`+bucket+`}`))
	failOn(t, "plan a new name", renamed.diags)
	status, _, err := tftypes.WalkAttributePath(renamed.state, tftypes.NewAttributePath().WithAttributeName("status"))
	if err != nil {
		t.Fatal(err)
	}
	if status.(tftypes.Value).IsKnown() {
		t.Error("a plan with a new name promises a status")
	}
	if len(renamed.replace) != 0 {
		t.Errorf("a new name replaces the storage: %v", renamed.replace)
	}
}

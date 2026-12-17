// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package plancheck warns, while planning, about a value that the planned
// request should not carry, or an effect that the plan's lines do not show.
//
// A warning, because an error would also stop a destroy or a `-replace`, which
// Terraform plans only after an ordinary plan. From `ModifyPlan`, because a
// validator would also warn under `terraform validate` and on a plan that
// changes nothing, neither of which sends the value.
//
// A warning quotes no value and no key: Terraform prints a provider's message as
// it is, and a provider cannot tell what the configuration marks as sensitive.
package plancheck

import (
	"context"
	"maps"
	"regexp"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// writes reports whether the plan creates or updates the resource.
func writes(req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) bool {
	return !resp.Plan.Raw.IsNull() && !resp.Plan.Raw.Equal(req.State.Raw)
}

// NullValues warns about a create or an update whose map of strings holds a
// null value.
func NullValues(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, attribute string) {
	if !writes(req, resp) {
		return
	}
	var planned attr.Value
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root(attribute), &planned)...)
	valuable, ok := planned.(basetypes.MapValuable)
	if !ok {
		return
	}
	values, diags := valuable.ToMapValue(ctx)
	resp.Diagnostics.Append(diags...)
	if !slices.ContainsFunc(slices.Collect(maps.Values(values.Elements())), attr.Value.IsNull) {
		return
	}
	// At the map and not at the key, because Terraform 1.14.8 crashes while it
	// looks for a key's line in a map that also has a number for a key. One text
	// for a create and an update, because Terraform shows only the update's warning
	// for a plan that replaces the resource, which creates one.
	resp.Diagnostics.AddAttributeWarning(path.Root(attribute), "Null value in "+attribute,
		"At least one key in "+attribute+" has a null value. On create the API refuses a null value, so the apply fails. On update the API removes the key, and every later plan shows it as a change. Leave such a key out instead.")
}

var contentSha256 = regexp.MustCompile(`^[a-f0-9]{64}$`)

// MemoryPrecondition warns about an update of a memory whose precondition has
// no hash or a malformed one. Only an update sends the precondition: a create
// does not, and nor does the create of a replacement.
func MemoryPrecondition(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || !writes(req, resp) {
		return
	}
	var store, plannedStore, hash types.String
	var kind attr.Value
	at := path.Root("precondition").AtName("content_sha256")
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("memory_store_id"), &store)...)
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root("memory_store_id"), &plannedStore)...)
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, at, &kind)...)
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, at.AtName("content_sha256"), &hash)...)
	if !plannedStore.Equal(store) || kind == nil || kind.IsNull() || kind.IsUnknown() || hash.IsUnknown() {
		return
	}
	// What the API does with any update, because `-replace` plans one and sends none.
	const fix = "Set it to the stored memory's content_sha256, or remove precondition."
	switch {
	case hash.IsNull():
		resp.Diagnostics.AddAttributeWarning(at, "No hash in precondition",
			"The precondition has no content_sha256, and the API refuses an update without one (64 lowercase hexadecimal characters). "+fix)
	case !contentSha256.MatchString(hash.ValueString()):
		resp.Diagnostics.AddAttributeWarning(at.AtName("content_sha256"), "Malformed hash in precondition",
			"The precondition's content_sha256 is not 64 lowercase hexadecimal characters, and the API refuses an update unless it is. "+fix)
	}
}

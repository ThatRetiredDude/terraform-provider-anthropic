// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package plancheck

import (
	"context"
	"net/url"
	"slices"
	"strings"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// A Check warns about a create or an update whose effect the plan's lines do not
// show. It warns only when the plan changes what has that effect.
type Check func(context.Context, resource.ModifyPlanRequest, *resource.ModifyPlanResponse)

type attributes interface {
	GetAttribute(context.Context, path.Path, any) diag.Diagnostics
}

// read drops what goes wrong, because a warning that cannot be worked out must
// not fail a plan.
func read[T attr.Value](ctx context.Context, from attributes, at path.Path) T {
	var value T
	from.GetAttribute(ctx, at, &value)
	return value
}

func isSet(value attr.Value) bool {
	return value != nil && !value.IsNull() && !value.IsUnknown()
}

func isNull(value attr.Value) bool {
	return value != nil && value.IsNull()
}

func changes(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse, at path.Path) bool {
	prior, planned := read[attr.Value](ctx, req.State, at), read[attr.Value](ctx, resp.Plan, at)
	return prior != nil && !prior.Equal(planned)
}

// ComplianceOff warns about a plan that turns the Compliance API off. A create
// counts, because it overwrites what the organization has.
func ComplianceOff(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	disabled := path.Root("state").AtName("disabled")
	if !isSet(read[attr.Value](ctx, resp.Plan, disabled)) || !changes(ctx, req, resp, disabled) {
		return
	}
	resp.Diagnostics.AddAttributeWarning(path.Root("state"), "Turning off the Compliance API stops activity recording",
		"Events missed while it's off can't be recovered. Existing events are kept, but can't be read until it's on again.")
}

// ClaudeTagEnabledCleared warns about an update that clears a stored enabled.
func ClaudeTagEnabledCleared(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	enabled := path.Root("settings").AtName("enabled")
	settings := read[attr.Value](ctx, resp.Plan, path.Root("settings"))
	if !isSet(settings) || !isNull(read[attr.Value](ctx, resp.Plan, enabled)) || !changes(ctx, req, resp, enabled) {
		return
	}
	resp.Diagnostics.AddAttributeWarning(path.Root("settings"), "Clearing enabled may turn Claude on or off",
		"Unless you set enabled, it will be inherited from the next level up. If no level sets it, Claude will be on.")
}

// ScheduleWithoutBudget warns about a plan that leaves a deployment with a
// schedule and no budget by adding or changing the one, or removing the other.
func ScheduleWithoutBudget(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	schedule, budget := path.Root("schedule"), path.Root("budget")
	if !isSet(read[attr.Value](ctx, resp.Plan, schedule)) || !isNull(read[attr.Value](ctx, resp.Plan, budget)) {
		return
	}
	// The expression, because any update marks the schedule's run times unknown.
	if !req.State.Raw.IsNull() && !changes(ctx, req, resp, budget) && !changes(ctx, req, resp, schedule.AtName("cron").AtName("expression")) {
		return
	}
	resp.Diagnostics.AddAttributeWarning(schedule, "Scheduled sessions have no budget",
		"Sessions will run with no spend cap of their own. Set budget to add one. The cap applies per session, not across runs.")
}

var (
	traces      = path.Root("traces")
	contentMode = traces.AtName("content_mode")
	workspaces  = path.Root("workspaces")
	endpointURL = path.Root("endpoint_url")
)

// ContentExport warns about a plan that sends a telemetry destination's content
// from every workspace, or to another host.
func ContentExport(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	stored := isContent(read[types.String](ctx, req.State, contentMode))
	mode := read[types.String](ctx, resp.Plan, contentMode)
	settings := read[attr.Value](ctx, resp.Plan, traces)
	unknown := mode.IsUnknown() || settings != nil && settings.IsUnknown()
	if !isContent(mode) && !(unknown && stored) {
		return
	}
	exported := stored && tracesOn(ctx, req.State)
	if tracesOn(ctx, resp.Plan) && coversUnlisted(ctx, resp.Plan) && (!exported || widens(ctx, req, resp)) {
		resp.Diagnostics.AddAttributeWarning(traces, "Prompts and responses will be exported from all workspaces",
			`The export includes tool inputs and outputs. It covers every current and future workspace you haven't excluded. To export less, use workspaces.include or set content_mode = "metadata_only".`)
	}
	// Also while traces are off, because turning them on later shows no host.
	prior, planned := read[types.String](ctx, req.State, endpointURL), read[types.String](ctx, resp.Plan, endpointURL)
	if isSet(prior) && (planned.IsUnknown() || host(prior.ValueString()) != host(planned.ValueString())) {
		resp.Diagnostics.AddAttributeWarning(endpointURL, "Prompts and responses may go to a new host",
			"This destination is set to export content, and its endpoint_url has a new host or isn't known yet. Make sure you trust the host.")
	}
}

// WholeOrganization warns that a telemetry destination reaches past the workspace
// and Region of a provider block on the AWS gateway.
func WholeOrganization(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if !widens(ctx, req, resp) {
		return
	}
	resp.Diagnostics.AddAttributeWarning(workspaces, "This destination covers workspaces in every AWS Region",
		"With all or exclude, it applies across your organization, regardless of the provider's workspace and Region. To narrow it, use workspaces.include.")
}

func isContent(mode types.String) bool {
	return strings.EqualFold(mode.ValueString(), "content")
}

func tracesOn(ctx context.Context, from attributes) bool {
	return !read[types.Bool](ctx, from, traces.AtName("enabled")).Equal(types.BoolValue(false))
}

// coversUnlisted reports whether a destination covers workspaces that it does
// not name.
func coversUnlisted(ctx context.Context, from attributes) bool {
	return isSet(read[attr.Value](ctx, from, workspaces.AtName("all"))) ||
		isSet(read[attr.Value](ctx, from, workspaces.AtName("exclude")))
}

// widens reports whether the plan moves a destination to all or exclude, or
// takes a workspace off its exclude list.
func widens(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) bool {
	if !coversUnlisted(ctx, resp.Plan) {
		return false
	}
	if !coversUnlisted(ctx, req.State) {
		return true
	}
	// Whatever the list in state holds, because on AWS it leaves out other Regions'
	// workspaces, and a move to all drops those too.
	if all := workspaces.AtName("all"); isSet(read[attr.Value](ctx, resp.Plan, all)) {
		return changes(ctx, req, resp, all)
	}
	excluded := workspaces.AtName("exclude").AtName("workspace_ids")
	planned := read[customfield.Set[types.String]](ctx, resp.Plan, excluded).Elements()
	return slices.ContainsFunc(read[customfield.Set[types.String]](ctx, req.State, excluded).Elements(), func(id attr.Value) bool {
		return !slices.ContainsFunc(planned, id.Equal)
	})
}

// host leaves out the scheme and port, because the API takes only https on 443.
func host(endpointURL string) string {
	u, err := url.Parse(endpointURL)
	if err != nil {
		return endpointURL
	}
	return strings.ToLower(u.Hostname())
}

// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package toolpolicy gives each `permission_policy` in the `tools` and `mcp_servers`
// of `anthropic_beta_agent` its default wherever the policy is left out.
//
// An update replaces the agent's whole `tools` list, and a policy that is not
// sent goes back to its default. So a policy set outside Terraform, where the
// configuration writes none, does not last. Planning the default makes such a
// reset show in the plan.
//
// Only policies have a default here. A tool's other settings, and the tools of a
// `configs` that is left out, are planned as they would be without this package.
//
// `anthropic_beta_bedrock_agent` has no part in this: on Amazon Bedrock, the
// service fills in a policy that the configuration leaves out.
package toolpolicy

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// defaults are the policies with a default of their own. A tool listed in the
// `configs` of a toolset has the policy of the toolset's `default_config`.
//
// They are the API's defaults under the `managed-agents-2026-04-01` beta, which
// the resource always sends. Another version of the API may have others.
var defaults = map[string]string{
	"mcp_servers.url.skills.enabled.default_config.permission_policy": "ask_once",
	"tools.custom.permission_policy":                                  "always_allow",
	"tools.agent_toolset_20260401.default_config.permission_policy":   "always_allow",
	"tools.mcp_toolset.default_config.permission_policy":              "always_ask",
}

// PlanDefaults plans the default wherever the configuration leaves it out,
// whatever state holds, so that the plan shows it and the apply sends it.
// ModifyPlan calls it before it looks for changes in the plan, of which this
// may be the only one.
//
// What the configuration writes always wins, and a value that it does not know
// until apply stays unknown. Only the configuration is read, so the plan that
// Terraform makes again during the apply agrees with the first one.
func PlanDefaults(req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	resp.Diagnostics.Append(fill(&resp.Plan.Raw, req.Config.Raw)...)
}

// SaveDefaults saves the default wherever the API's response left it out, which
// is one way for the API to say that the default applies. Saved as null, it
// would show as a change in every plan. Read calls it: a create and an update
// already save what was planned wherever the response has nothing.
func SaveDefaults(state *tfsdk.State) diag.Diagnostics {
	return fill(&state.Raw, state.Raw)
}

// fill sets each place in agent that source leaves out to its default.
func fill(agent *tftypes.Value, source tftypes.Value) diag.Diagnostics {
	filled, err := tftypes.Transform(*agent, func(at *tftypes.AttributePath, value tftypes.Value) (tftypes.Value, error) {
		if written(source, at).IsNull() {
			return byDefault(source, at, value), nil
		}
		return value, nil
	})
	if err != nil {
		return diag.Diagnostics{diag.NewErrorDiagnostic("Could not fill in the default permission policies of tools", err.Error())}
	}
	*agent = filled
	return nil
}

// byDefault is what a place that source leaves out holds: its default, or value
// if it has none.
func byDefault(source tftypes.Value, at *tftypes.AttributePath, value tftypes.Value) tftypes.Value {
	steps, typ := at.Steps(), value.Type()
	if choice := defaults[place(at)]; choice != "" {
		return policy(typ, choice)
	}
	if len(steps) < 4 {
		return value
	}
	// The other places are in a toolset, the third step after `tools` and an index.
	ofToolset := tftypes.NewAttributePathWithSteps(steps[:3]).WithAttributeName("default_config").WithAttributeName("permission_policy")
	choice, inherited := defaults[place(ofToolset)], written(source, ofToolset)
	switch {
	case choice == "":
		return value
	case len(steps) == 4 && steps[3] == tftypes.AttributeName("default_config") && !value.IsKnown():
		// The rest of it is still the API's to fill in.
		return object(typ, tftypes.UnknownValue, "permission_policy", func(typ tftypes.Type) tftypes.Value { return policy(typ, choice) })
	case steps[3] != tftypes.AttributeName("configs") || at.LastStep() != tftypes.AttributeName("permission_policy"):
		return value
	case written(source, tftypes.NewAttributePathWithSteps(steps[:4])).IsNull():
		// The whole `configs` is left out, so only state lists this tool.
		return value
	case inherited.IsNull():
		return policy(typ, choice)
	case !inherited.IsKnown():
		return tftypes.NewValue(typ, tftypes.UnknownValue)
	}
	return inherited
}

// written is what source holds at a place. Where it has no such place, that is
// the null or unknown value that the place would be inside.
func written(source tftypes.Value, at *tftypes.AttributePath) tftypes.Value {
	for {
		if found, _, err := tftypes.WalkAttributePath(source, at); err == nil {
			return found.(tftypes.Value)
		}
		at = at.WithoutLastStep()
	}
}

// place is the dot-separated attribute names of a path, list indexes left out.
func place(at *tftypes.AttributePath) string {
	var names []string
	for _, step := range at.Steps() {
		if name, ok := step.(tftypes.AttributeName); ok {
			names = append(names, string(name))
		}
	}
	return strings.Join(names, ".")
}

// policy is a policy such as `{ always_allow = {} }`.
func policy(typ tftypes.Type, choice string) tftypes.Value {
	return object(typ, nil, choice, func(typ tftypes.Type) tftypes.Value {
		return tftypes.NewValue(typ, map[string]tftypes.Value{})
	})
}

// object has one attribute set. Its others hold rest: null, or not known.
func object(typ tftypes.Type, rest any, name string, set func(tftypes.Type) tftypes.Value) tftypes.Value {
	types := typ.(tftypes.Object).AttributeTypes
	attributes := make(map[string]tftypes.Value, len(types))
	for other, typ := range types {
		attributes[other] = tftypes.NewValue(typ, rest)
	}
	attributes[name] = set(types[name])
	return tftypes.NewValue(typ, attributes)
}

// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package toolpolicy gives the `permission_policy` of a custom tool of
// `anthropic_beta_agent` its default wherever the policy is left out.
//
// An update replaces the agent's whole `tools` list, and a custom tool sent
// with no policy gets the default. So a policy set outside Terraform, on a tool
// whose configuration writes none, does not last. Planning the default makes
// every such reset show in the plan.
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

// customToolPolicy is the place in an agent that gets the default. The other
// kinds of tool get none here: their default depends on the toolset.
const customToolPolicy = "tools.custom.permission_policy"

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

// fill sets the policy of each custom tool in agent to the default, wherever it
// is null in source.
func fill(agent *tftypes.Value, source tftypes.Value) diag.Diagnostics {
	filled, err := tftypes.Transform(*agent, func(at *tftypes.AttributePath, value tftypes.Value) (tftypes.Value, error) {
		if place(at) != customToolPolicy {
			return value, nil
		}
		// The walk fails where source has no such place: inside a null or unknown value.
		if found, _, err := tftypes.WalkAttributePath(source, at); err != nil || !found.(tftypes.Value).IsNull() {
			return value, nil
		}
		return alwaysAllow(value.Type().(tftypes.Object)), nil
	})
	if err != nil {
		return diag.Diagnostics{diag.NewErrorDiagnostic("Could not fill in the default permission policy of custom tools", err.Error())}
	}
	*agent = filled
	return nil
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

// alwaysAllow is the default, `{ always_allow = {} }`.
func alwaysAllow(policy tftypes.Object) tftypes.Value {
	attributes := make(map[string]tftypes.Value, len(policy.AttributeTypes))
	for name, typ := range policy.AttributeTypes {
		attributes[name] = tftypes.NewValue(typ, nil)
	}
	attributes["always_allow"] = tftypes.NewValue(policy.AttributeTypes["always_allow"], map[string]tftypes.Value{})
	return tftypes.NewValue(policy, attributes)
}

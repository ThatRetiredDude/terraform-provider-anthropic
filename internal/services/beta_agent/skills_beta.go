// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_agent

import (
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const skillsBeta = "managed-agents-mcp-skills-2026-12-18"

// withSkillsBeta adds skillsBeta if a plan or state has an MCP server's skills.
// State counts because an update without the beta keeps the saved skills.
func withSkillsBeta(betas []string, agents ...tftypes.Value) []string {
	if slices.Contains(betas, skillsBeta) || !slices.ContainsFunc(agents, hasMCPSkills) {
		return betas
	}
	return append(betas, skillsBeta)
}

func hasMCPSkills(agent tftypes.Value) bool {
	found := false
	_ = tftypes.Walk(agent, func(at *tftypes.AttributePath, value tftypes.Value) (bool, error) {
		found = found || isMCPSkills(at) && !value.IsNull()
		return !found, nil
	})
	return found
}

// unsetDisabledSkills saves disabled skills as null, except for the servers in
// keep. The API answers `disabled` for a server that never set `skills`, which
// would otherwise show as a change in every plan.
func unsetDisabledSkills(state *tfsdk.State, keep []string) diag.Diagnostics {
	saved, err := tftypes.Transform(state.Raw, func(at *tftypes.AttributePath, value tftypes.Value) (tftypes.Value, error) {
		if name, ok := disabledServer(state.Raw, at); ok && !slices.Contains(keep, name) {
			return tftypes.NewValue(value.Type(), nil), nil
		}
		return value, nil
	})
	if err != nil {
		return diag.Diagnostics{diag.NewErrorDiagnostic("Could not save the skills of MCP servers", err.Error())}
	}
	state.Raw = saved
	return nil
}

func disabledServers(agent tftypes.Value) (names []string) {
	_ = tftypes.Walk(agent, func(at *tftypes.AttributePath, _ tftypes.Value) (bool, error) {
		if name, ok := disabledServer(agent, at); ok {
			names = append(names, name)
		}
		return true, nil
	})
	return names
}

// disabledServer is the server's name, if at holds its skills and they are disabled.
func disabledServer(agent tftypes.Value, at *tftypes.AttributePath) (name string, ok bool) {
	if !isMCPSkills(at) {
		return "", false
	}
	disabled, _, err := tftypes.WalkAttributePath(agent, at.WithAttributeName("disabled"))
	if err != nil || disabled.(tftypes.Value).IsNull() {
		return "", false
	}
	server, _, err := tftypes.WalkAttributePath(agent, at.WithoutLastStep().WithAttributeName("name"))
	ok = err == nil && server.(tftypes.Value).As(&name) == nil
	return name, ok
}

func isMCPSkills(at *tftypes.AttributePath) bool {
	steps := at.Steps()
	return len(steps) > 1 && steps[0] == tftypes.AttributeName("mcp_servers") && at.LastStep() == tftypes.AttributeName("skills")
}

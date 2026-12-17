// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package choiceupgrade_test

import (
	"context"
	"fmt"
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_agent"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_bedrock_agent"
)

// agentKind is a kind of agent. Of its choices, these tests look at each tool's
// `permission_policy`.
type agentKind struct {
	kind
	// places are where only this kind of agent holds a policy. Each is an agent's
	// state with %s where the policy goes.
	places map[string]string
	// saved are the policies that only this kind's saved state file holds.
	saved []savedPolicy
	// custom is where that file, and the request, hold the custom tool.
	custom string
}

// savedPolicy is a policy in a saved state file: what holds it in the state,
// what holds it in the request, and which policy it is.
type savedPolicy struct{ state, sent, policy string }

func eachAgentKind(t *testing.T, test func(t *testing.T, k agentKind)) {
	t.Parallel()
	for _, k := range []agentKind{
		{
			kind:   kind{typeName: "anthropic_beta_agent", schema: beta_agent.ResourceSchema, sent: sent[beta_agent.BetaAgentModel]},
			custom: "tools.2",
		},
		{
			kind:   kind{typeName: "anthropic_beta_bedrock_agent", schema: beta_bedrock_agent.ResourceSchema, sent: sent[beta_bedrock_agent.BetaBedrockAgentModel]},
			custom: "tools.3",
			places: map[string]string{
				"memory toolset default_config": `{"tools":[{"memory_toolset_20261030":{"default_config":{"permission_policy":%s}}}]}`,
				"memory toolset configs":        `{"tools":[{"memory_toolset_20261030":{"configs":[{"name":"memory_read"},{"name":"memory_write","permission_policy":%s}]}}]}`,
			},
			saved: []savedPolicy{
				{"tools.2.memory_toolset_20261030.default_config", "tools.2.default_config", "always_ask"},
				{"tools.2.memory_toolset_20261030.configs.0", `tools.2.configs.#(name=="memory_read")`, "always_allow"},
				{"tools.2.memory_toolset_20261030.configs.1", `tools.2.configs.#(name=="memory_delete")`, "always_ask"},
			},
		},
	} {
		t.Run(k.typeName, func(t *testing.T) {
			t.Parallel()
			test(t, k)
		})
	}
}

// Version 0 state reads as the current state that says the same thing, wherever
// a tool can hold a policy.
func TestFromStrings_everyPolicy(t *testing.T) {
	eachAgentKind(t, func(t *testing.T, k agentKind) {
		places := map[string]string{
			"toolset default_config":     `{"tools":[{"agent_toolset_20260401":{"default_config":{"permission_policy":%s}}}]}`,
			"mcp_toolset default_config": `{"tools":[{"mcp_toolset":{"default_config":{"permission_policy":%s}}}]}`,
			"mcp_toolset configs":        `{"tools":[{"custom":{"name":"first"}},{"mcp_toolset":{"configs":[{"name":"a"},{"name":"b","permission_policy":%s}]}}]}`,
			"custom":                     `{"tools":[{"custom":{"permission_policy":%s}}]}`,
		}
		for _, tool := range []string{"bash", "edit", "read", "write", "glob", "grep", "web_fetch", "web_search"} {
			places["toolset configs "+tool] = `{"tools":[{"agent_toolset_20260401":{"configs":[{"` + tool + `":{"permission_policy":%s}}]}}]}`
		}
		maps.Copy(places, k.places)
		if got, want := len(places), countPolicies(k.schema(context.Background()).Attributes); got != want {
			t.Errorf("%d places are tested, and the schema has a policy in %d", got, want)
		}
		policies := map[string]string{
			`"always_allow"`: `{"always_allow":{},"always_ask":null,"auto":null}`,
			`"always_ask"`:   `{"always_allow":null,"always_ask":{},"auto":null}`,
			`"auto"`:         `{"always_allow":null,"always_ask":null,"auto":{}}`,
			`"Always_ASK"`:   `{"always_allow":null,"always_ask":{},"auto":null}`,
			`null`:           `null`,
		}

		for place, state := range places {
			noPolicy := k.mustRead(t, k.current(), fmt.Sprintf(state, "null"))
			for saved, upgraded := range policies {
				t.Run(place+" "+saved, func(t *testing.T) {
					t.Parallel()
					got := k.mustRead(t, 0, fmt.Sprintf(state, saved))
					want := k.mustRead(t, k.current(), fmt.Sprintf(state, upgraded))
					if !got.Equal(want) {
						t.Errorf("got %s\nwant %s", got, want)
					}
					if upgraded != "null" && want.Equal(noPolicy) {
						t.Fatalf("the schema has no policy at %s, so this case checks nothing", place)
					}
				})
			}
		}
	})
}

// countPolicies counts the `permission_policy` attributes at any depth.
func countPolicies(attributes map[string]schema.Attribute) (count int) {
	for name, attribute := range attributes {
		if name == "mcp_servers" {
			continue // version 0 had no policy there
		}
		if name == "permission_policy" {
			count++
		} else if nested, ok := attribute.(schema.NestedAttribute); ok {
			count += countPolicies(nested.GetNestedObject().(schema.NestedAttributeObject).Attributes)
		}
	}
	return count
}

// Only a tool's policy changes: the rest reads as it does when no upgrade is
// needed.
func TestFromStrings_policiesLeaveTheRest(t *testing.T) {
	eachAgentKind(t, func(t *testing.T, k agentKind) {
		for name, state := range map[string]string{
			"a metadata key with the same name": `{"id":"agent_1","metadata":{"permission_policy":"always_ask"}}`,
			"an input schema that mentions it":  `{"tools":[{"custom":{"input_schema":"{\"properties\":{\"permission_policy\":{\"const\":\"auto\"}}}"}}]}`,
			"an integer a float would round":    `{"version":9007199254740993}`,
			"an empty tools list":               `{"id":"agent_1","tools":[]}`,
			"no tools":                          `{"id":"agent_1","tools":null}`,
			"an attribute the schema lacks":     `{"id":"agent_1","retired":true}`,
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				got, want := k.mustRead(t, 0, state), k.mustRead(t, k.current(), state)
				if !got.Equal(want) {
					t.Errorf("got %s\nwant %s", got, want)
				}
			})
		}
	})
}

// State that cannot be upgraded stops the plan with an error that says what is
// wrong and how to get past it.
func TestFromStrings_policyErrors(t *testing.T) {
	eachAgentKind(t, func(t *testing.T, k agentKind) {
		importIt := "terraform import " + k.typeName + ".<name> agent_1"
		for name, test := range map[string]struct {
			state string
			want  []string
		}{
			"a policy this version cannot express": {
				`{"id":"agent_1","tools":[{"custom":{"name":"first"}},{"agent_toolset_20260401":{"configs":[{"bash":{"permission_policy":"sometimes"}}]}},{"custom":{"name":"last"}}]}`,
				[]string{`tools[1].agent_toolset_20260401.configs[0].bash.permission_policy is "sometimes"`, importIt},
			},
			"two of them, both are named": {
				`{"id":"agent_1","tools":[{"mcp_toolset":{"default_config":{"permission_policy":"never"},"configs":[{"permission_policy":"sometimes"}]}}]}`,
				[]string{`tools[0].mcp_toolset.configs[0].permission_policy is "sometimes"`, `tools[0].mcp_toolset.default_config.permission_policy is "never"`},
			},
			"a policy that is neither a string nor an object": {
				`{"id":"agent_1","tools":[{"custom":{"permission_policy":5}}]}`,
				[]string{`AttributeName("permission_policy")`, importIt},
			},
			"not JSON": {`{`, nil},
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				_, diags := k.read(t, 0, test.state)
				if len(diags) != 1 || diags[0].Severity != tfprotov6.DiagnosticSeverityError {
					t.Fatalf("got %d diagnostics, want one error: %+v", len(diags), diags)
				}
				for _, want := range append(test.want, "terraform state rm "+k.typeName+".<name>") {
					if !strings.Contains(diags[0].Detail, want) {
						t.Errorf("the error does not say %q:\n%s", want, diags[0].Detail)
					}
				}
			})
		}
	})
}

// Each file in testdata/policies is a state file that Terraform wrote with
// version 0.1.0 of the provider, for an agent with a policy in every place that
// version had one. A local stand-in answered for the API, so the ids, ARNs and
// times are made up. After the upgrade the state holds the same policies, and
// nothing else differs.
func TestFromStrings_savedPolicies(t *testing.T) {
	eachAgentKind(t, func(t *testing.T, k agentKind) {
		file, err := os.ReadFile("testdata/policies/" + k.typeName + "_v0.json")
		if err != nil {
			t.Fatal(err)
		}
		instance := gjson.GetBytes(file, "resources.0.instances.0")
		if version := instance.Get("schema_version").Raw; version != "0" {
			t.Fatalf("the file holds schema version %q, want 0", version)
		}
		attributes := instance.Get("attributes").Raw

		saved := append([]savedPolicy{
			{"tools.0.agent_toolset_20260401.default_config", "tools.0.default_config", "always_allow"},
			{"tools.1.mcp_toolset.default_config", "tools.1.default_config", "always_ask"},
			{"tools.1.mcp_toolset.configs.0", `tools.1.configs.#(name=="search")`, "always_allow"},
		}, k.saved...)
		for i, tool := range [][2]string{
			{"bash", "always_ask"}, {"edit", "auto"}, {"read", "always_allow"}, {"write", "always_ask"},
			{"glob", "auto"}, {"grep", "always_allow"}, {"web_fetch", "always_ask"}, {"web_search", "auto"},
		} {
			saved = append(saved, savedPolicy{
				fmt.Sprintf("tools.0.agent_toolset_20260401.configs.%d.%s", i, tool[0]), fmt.Sprintf("tools.0.configs.#(name==%q)", tool[0]), tool[1],
			})
		}

		// The same state with every policy written as an object needs no upgrade.
		// It does not read at all if the list above misses a policy.
		rewritten := attributes
		for _, p := range saved {
			if got := gjson.Get(attributes, p.state+".permission_policy").String(); got != p.policy {
				t.Errorf("the file holds %q at %s, want %q", got, p.state, p.policy)
			}
			if rewritten, err = sjson.SetRaw(rewritten, p.state+".permission_policy", `{"`+p.policy+`":{}}`); err != nil {
				t.Fatal(err)
			}
		}
		got, want := k.mustRead(t, 0, attributes), k.mustRead(t, k.current(), rewritten)
		if !got.Equal(want) {
			diff, err := want.Diff(got)
			t.Errorf("the upgraded state differs: %v %v", diff, err)
		}

		// The objects mean to the API what the strings meant.
		body := k.sent(t, tfsdk.State{Schema: k.schema(context.Background()), Raw: got})
		sends := map[string]string{
			"metadata.permission_policy":                                 "always_ask",
			k.custom + ".name":                                           "get_weather",
			k.custom + ".permission_policy":                              "",
			k.custom + ".input_schema.properties.permission_policy.type": "string",
		}
		for _, p := range saved {
			sends[p.sent+".permission_policy.type"] = p.policy
		}
		for path, want := range sends {
			if got := gjson.GetBytes(body, path).String(); got != want {
				t.Errorf("%s is %q, want %q, in %s", path, got, want, body)
			}
		}
		// Without its saved value the agent would read as protected, and Terraform
		// would refuse to destroy it.
		if v, _, err := tftypes.WalkAttributePath(got, tftypes.NewAttributePath().WithAttributeName("deletion_protection")); err != nil || !tftypes.NewValue(tftypes.Bool, false).Equal(v.(tftypes.Value)) {
			t.Errorf("deletion_protection is %v, want false (%v)", v, err)
		}
	})
}

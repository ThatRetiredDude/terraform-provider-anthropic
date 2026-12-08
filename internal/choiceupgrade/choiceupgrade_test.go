// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package choiceupgrade_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	"github.com/anthropics/terraform-provider-anthropic/internal"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_agent"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_bedrock_agent"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_tag_slack_channel"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_claude_tag_slack_workspace"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_deployment"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_telemetry_destination"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/compliance_settings"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/external_key"
)

var provider = providerserver.NewProtocol6(internal.NewProvider("test")())()

// kind is a resource type whose saved choices were strings.
type kind struct {
	typeName string
	schema   func(context.Context) schema.Schema
	// sent is the request that would create the resource a state holds.
	sent func(*testing.T, tfsdk.State) []byte
	// saved are the choices that the type's saved state file holds as strings.
	saved []savedChoice
	// sends is what else that request holds, by where it holds it.
	sends map[string]string
}

// savedChoice is a choice in a saved state file: where the state holds it,
// where the request does (nowhere, if only the API sets it), and which it is.
type savedChoice struct{ state, sent, choice string }

// toolChoices are the choices that both kinds of agent save for their tools.
func toolChoices() []savedChoice {
	saved := []savedChoice{
		{"model.effort", "model.effort", "medium"},
		{"tools.0.agent_toolset_20260401.default_config.permission_policy", "tools.0.default_config.permission_policy", "always_allow"},
		{"tools.0.agent_toolset_20260401.configs.6.web_fetch.url_sources.user_input", `tools.0.configs.#(name=="web_fetch").url_sources.user_input`, "all"},
		{"tools.1.mcp_toolset.default_config.permission_policy", "tools.1.default_config.permission_policy", "always_ask"},
		{"tools.1.mcp_toolset.configs.0.permission_policy", `tools.1.configs.#(name=="search").permission_policy`, "always_allow"},
	}
	for i, tool := range [][2]string{
		{"bash", "always_ask"}, {"edit", "auto"}, {"read", "always_allow"}, {"write", "always_ask"},
		{"glob", "auto"}, {"grep", "always_allow"}, {"web_fetch", "always_ask"}, {"web_search", "auto"},
	} {
		saved = append(saved, savedChoice{
			fmt.Sprintf("tools.0.agent_toolset_20260401.configs.%d.%s.permission_policy", i, tool[0]),
			fmt.Sprintf("tools.0.configs.#(name==%q).permission_policy", tool[0]), tool[1],
		})
	}
	return saved
}

// lookAlikes are values in an agent's saved state file that read like a choice
// and are not one. custom is where the request holds the custom tool.
func lookAlikes(custom string) map[string]string {
	return map[string]string{
		"metadata.permission_policy": "always_ask",
		"metadata.effort":            "high",
		custom + ".name":             "get_weather",
		custom + ".input_schema.properties.permission_policy.type": "string",
	}
}

func eachKind(t *testing.T, test func(t *testing.T, k kind)) {
	t.Parallel()
	for _, k := range []kind{
		{
			typeName: "anthropic_beta_agent", schema: beta_agent.ResourceSchema, sent: sent[beta_agent.BetaAgentModel],
			saved: append(toolChoices(),
				savedChoice{"multiagent.multiagent_20261001.subagents.enabled.inline_agents", "multiagent.subagents.inline_agents", "disabled"},
				savedChoice{"multiagent.multiagent_20261001.workflows.enabled.inline_agents", "multiagent.workflows.inline_agents", "enabled"},
			),
			sends: lookAlikes("tools.2"),
		},
		{
			typeName: "anthropic_beta_bedrock_agent", schema: beta_bedrock_agent.ResourceSchema, sent: sent[beta_bedrock_agent.BetaBedrockAgentModel],
			saved: append(toolChoices(),
				savedChoice{"tools.2.memory_toolset_20261030.default_config.permission_policy", "tools.2.default_config.permission_policy", "always_ask"},
				savedChoice{"tools.2.memory_toolset_20261030.configs.0.permission_policy", `tools.2.configs.#(name=="memory_read").permission_policy`, "always_allow"},
				savedChoice{"tools.2.memory_toolset_20261030.configs.1.permission_policy", `tools.2.configs.#(name=="memory_delete").permission_policy`, "always_ask"},
			),
			sends: lookAlikes("tools.3"),
		},
		{
			typeName: "anthropic_beta_claude_tag_slack_channel", schema: beta_claude_tag_slack_channel.ResourceSchema, sent: sent[beta_claude_tag_slack_channel.BetaClaudeTagSlackChannelModel],
			saved: []savedChoice{
				{"settings.guest_policy", "settings.guest_policy", "restrict"},
				{"settings.reply_mode", "settings.reply_mode", "mention_only"},
			},
		},
		{
			// A workspace never stores a reply mode.
			typeName: "anthropic_beta_claude_tag_slack_workspace", schema: beta_claude_tag_slack_workspace.ResourceSchema, sent: sent[beta_claude_tag_slack_workspace.BetaClaudeTagSlackWorkspaceModel],
			saved: []savedChoice{{"settings.guest_policy", "settings.guest_policy", "channel_only"}},
		},
		{
			typeName: "anthropic_compliance_settings", schema: compliance_settings.ResourceSchema, sent: sent[compliance_settings.ComplianceSettingsModel],
			saved: []savedChoice{{"state", "state", "enabled"}},
		},
		{
			typeName: "anthropic_beta_deployment", schema: beta_deployment.ResourceSchema, sent: sent[beta_deployment.BetaDeploymentModel],
			saved: []savedChoice{{"paused_reason.error.error", "", "environment_archived_error"}},
		},
		{
			typeName: "anthropic_beta_telemetry_destination", schema: beta_telemetry_destination.ResourceSchema, sent: sent[beta_telemetry_destination.BetaTelemetryDestinationModel],
			saved: []savedChoice{{"state.disabled.reason", "", "sustained_failure"}},
		},
		{
			typeName: "anthropic_external_key", schema: external_key.ResourceSchema, sent: sent[external_key.ExternalKeyModel],
			saved: []savedChoice{{"attachment", "", "unattached"}},
		},
	} {
		t.Run(k.typeName, func(t *testing.T) {
			t.Parallel()
			test(t, k)
		})
	}
}

func sent[M json.Marshaler](t *testing.T, state tfsdk.State) []byte {
	t.Helper()
	var model M
	if diags := state.Get(context.Background(), &model); diags.HasError() {
		t.Fatalf("decode into the model: %v", diags)
	}
	body, err := model.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func (k kind) current() int64 { return k.schema(context.Background()).Version }

func (k kind) isAgent() bool { return strings.HasSuffix(k.typeName, "_agent") }

// readOnly says whether a path holds an attribute that only the API sets. A
// list's element is not an attribute.
func (k kind) readOnly(at path.Path) bool {
	ctx := context.Background()
	attribute, diags := k.schema(ctx).AttributeAtPath(ctx, at)
	return !diags.HasError() && attribute.IsComputed() && !attribute.IsOptional()
}

// savedState returns the attributes in the type's saved state file.
func (k kind) savedState(t *testing.T) string {
	t.Helper()
	file, err := os.ReadFile("testdata/" + k.typeName + "_v0.json")
	if err != nil {
		t.Fatal(err)
	}
	instance := gjson.GetBytes(file, "resources.0.instances.0")
	if version := instance.Get("schema_version").Raw; version != "0" {
		t.Fatalf("the file holds schema version %q, want 0", version)
	}
	return instance.Get("attributes").Raw
}

// set returns a state with the value at a path replaced.
func set(t *testing.T, state, at, value string) string {
	t.Helper()
	state, err := sjson.SetRaw(state, at, value)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

// read hands a resource's saved attributes to the whole provider the way
// Terraform does before every plan, and returns what the provider makes of
// them under the current schema.
func (k kind) read(t *testing.T, schemaVersion int64, attributes string) (tftypes.Value, []*tfprotov6.Diagnostic) {
	t.Helper()
	ctx := context.Background()
	resp, err := provider.UpgradeResourceState(ctx, &tfprotov6.UpgradeResourceStateRequest{
		TypeName: k.typeName,
		Version:  schemaVersion,
		RawState: &tfprotov6.RawState{JSON: []byte(attributes)},
	})
	if err != nil {
		t.Fatalf("upgrade %s: %v", attributes, err)
	}
	if resp.UpgradedState == nil {
		return tftypes.Value{}, resp.Diagnostics
	}
	value, err := resp.UpgradedState.Unmarshal(k.schema(ctx).Type().TerraformType(ctx))
	if err != nil {
		t.Fatalf("decode the upgraded state of %s: %v", attributes, err)
	}
	return value, resp.Diagnostics
}

func (k kind) mustRead(t *testing.T, schemaVersion int64, attributes string) tftypes.Value {
	t.Helper()
	value, diags := k.read(t, schemaVersion, attributes)
	for _, d := range diags {
		t.Fatalf("upgrade %s: %s: %s", attributes, d.Summary, d.Detail)
	}
	return value
}

// mustFail returns the one error that reading version 0 state stops with.
func (k kind) mustFail(t *testing.T, attributes string) string {
	t.Helper()
	_, diags := k.read(t, 0, attributes)
	if len(diags) != 1 || diags[0].Severity != tfprotov6.DiagnosticSeverityError {
		t.Fatalf("got %d diagnostics, want one error: %+v", len(diags), diags)
	}
	return diags[0].Detail
}

// place is an attribute that holds a choice: an object whose every attribute is
// an object.
type place struct {
	// at prints as what an error calls it.
	at path.Path
	// state is a resource's state with %s where the choice goes.
	state   string
	choices []string
}

// places finds every place at or below a part of the schema, so a choice that
// the schema gains is tested without being listed here.
func places(part tftypes.Type, at path.Path, state string) (found []place) {
	switch part := part.(type) {
	case tftypes.Object:
		isChoice := !at.Equal(path.Empty()) && len(part.AttributeTypes) > 0
		for name, attribute := range part.AttributeTypes {
			_, isObject := attribute.(tftypes.Object)
			isChoice = isChoice && isObject
			found = append(found, places(attribute, at.AtName(name), fmt.Sprintf(state, `{"`+name+`":%s}`))...)
		}
		if isChoice {
			found = append(found, place{at, state, slices.Sorted(maps.Keys(part.AttributeTypes))})
		}
	case tftypes.List:
		return places(part.ElementType, at.AtListIndex(0), fmt.Sprintf(state, "[%s]"))
	case tftypes.Set:
		return places(part.ElementType, at.AtListIndex(0), fmt.Sprintf(state, "[%s]"))
	case tftypes.Map:
		return places(part.ElementType, at.AtMapKey("key"), fmt.Sprintf(state, `{"key":%s}`))
	}
	return found
}

// Each type has an upgrade from version 0, and version 1 is its current one.
func TestFromStrings_schemaVersion(t *testing.T) {
	eachKind(t, func(t *testing.T, k kind) {
		if version := k.current(); version != 1 {
			t.Errorf("%s is at schema version %d. FromStrings upgrades to the current schema, so it is right only while that is version 1: give the upgrade from version 0 a fixed target before raising the version.", k.typeName, version)
		}
		k.mustRead(t, 0, `{}`)
	})
}

// Version 0 state reads as the current state that says the same thing, wherever
// the schema has a choice and whichever it is.
func TestFromStrings_everyChoice(t *testing.T) {
	eachKind(t, func(t *testing.T, k kind) {
		ctx := context.Background()
		found := places(k.schema(ctx).Type().TerraformType(ctx), path.Empty(), "%s")
		for _, p := range found {
			t.Run(p.at.String(), func(t *testing.T) {
				t.Parallel()
				same := func(saved, upgraded string) {
					t.Helper()
					got, want := k.mustRead(t, 0, fmt.Sprintf(p.state, saved)), k.mustRead(t, k.current(), fmt.Sprintf(p.state, upgraded))
					if !got.Equal(want) {
						t.Errorf("%s reads as %s\nwant %s", saved, got, want)
					}
				}
				same("null", "null")
				for _, choice := range p.choices {
					object := `{"` + choice + `":{}}`
					same(`"`+choice+`"`, object)
					same(`"`+strings.ToUpper(choice)+`"`, object)
					// A build from before the schema version was raised saved objects at version 0.
					same(object, object)
					if k.mustRead(t, k.current(), fmt.Sprintf(p.state, object)).Equal(k.mustRead(t, k.current(), fmt.Sprintf(p.state, "null"))) {
						t.Errorf("%s reads like null, so these cases check nothing", object)
					}
				}
				if k.readOnly(p.at) {
					same(`"sometimes"`, `{}`)
					return
				}
				detail := k.mustFail(t, fmt.Sprintf(p.state, `"sometimes"`))
				for _, want := range []string{p.at.String() + ` is "sometimes"`, "terraform state rm " + k.typeName + ".<name>"} {
					if !strings.Contains(detail, want) {
						t.Errorf("the error does not say %q:\n%s", want, detail)
					}
				}
			})
		}
		// The search finds the choices that version 0.1.0 is known to have saved.
		for _, saved := range k.saved {
			at := listIndex.ReplaceAllString(saved.state, "[0]")
			if !slices.ContainsFunc(found, func(p place) bool { return p.at.String() == at }) {
				t.Errorf("no place found at %s", at)
			}
		}
	})
}

// listIndex is a list index in a path into a saved state file.
var listIndex = regexp.MustCompile(`\.\d+`)

// Only a choice changes: the rest reads as it does when no upgrade is needed.
func TestFromStrings_leavesTheRest(t *testing.T) {
	eachKind(t, func(t *testing.T, k kind) {
		states := map[string]string{
			"nothing saved":                 `{}`,
			"an attribute the schema lacks": `{"retired":"high"}`,
		}
		if k.isAgent() {
			maps.Copy(states, map[string]string{
				"metadata keys with the same names": `{"id":"agent_1","metadata":{"permission_policy":"always_ask","effort":"high"}}`,
				"an input schema that mentions one": `{"tools":[{"custom":{"input_schema":"{\"properties\":{\"permission_policy\":{\"const\":\"auto\"}}}"}}]}`,
				"an integer a float would round":    `{"version":9007199254740993}`,
				"an empty tools list":               `{"id":"agent_1","tools":[]}`,
				"no tools":                          `{"id":"agent_1","tools":null}`,
			})
		}
		for name, state := range states {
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
func TestFromStrings_errors(t *testing.T) {
	eachKind(t, func(t *testing.T, k kind) {
		type failure struct {
			state string
			want  []string
		}
		recovery := "terraform import " + k.typeName + ".<name>"
		if k.typeName == "anthropic_compliance_settings" {
			recovery = "terraform apply"
		}
		tests := map[string]failure{"not JSON": {`{`, []string{recovery}}}
		switch {
		case k.isAgent():
			importIt := recovery + " agent_1"
			tests["a choice this version cannot express"] = failure{
				`{"id":"agent_1","tools":[{"custom":{"name":"first"}},{"agent_toolset_20260401":{"configs":[{"bash":{"permission_policy":"sometimes"}}]}},{"custom":{"name":"last"}}]}`,
				[]string{`tools[1].agent_toolset_20260401.configs[0].bash.permission_policy is "sometimes"`, importIt},
			}
			tests["three of them, all are named"] = failure{
				`{"id":"agent_1","model":{"effort":"extreme"},"tools":[{"mcp_toolset":{"default_config":{"permission_policy":"never"},"configs":[{"permission_policy":"sometimes"}]}}]}`,
				[]string{`model.effort is "extreme"`, `tools[0].mcp_toolset.configs[0].permission_policy is "sometimes"`, `tools[0].mcp_toolset.default_config.permission_policy is "never"`},
			}
			tests["a choice that is neither a string nor an object"] = failure{
				`{"id":"agent_1","model":{"effort":5}}`,
				[]string{`AttributeName("effort")`, importIt},
			}
		case k.typeName == "anthropic_compliance_settings":
			tests["a type that cannot be imported"] = failure{`{"state":"sometimes"}`, []string{`state is "sometimes"`, recovery}}
		}
		for name, test := range tests {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				detail := k.mustFail(t, test.state)
				for _, want := range append(test.want, "terraform state rm "+k.typeName+".<name>") {
					if !strings.Contains(detail, want) {
						t.Errorf("the error does not say %q:\n%s", want, detail)
					}
				}
			})
		}
	})
}

// Each file in testdata is a state file that Terraform wrote with version 0.1.0
// of the provider, unedited. A local stand-in answered for the API, so the ids,
// ARNs and times are made up. After the upgrade the state holds the same
// choices, and nothing else differs.
func TestFromStrings_savedStateFile(t *testing.T) {
	eachKind(t, func(t *testing.T, k kind) {
		attributes := k.savedState(t)

		// The same state with every choice written as an object needs no upgrade.
		// It does not read at all if k.saved misses a choice.
		rewritten := attributes
		for _, c := range k.saved {
			if got := gjson.Get(attributes, c.state); got.Type != gjson.String || got.Str != c.choice {
				t.Errorf("the file holds %s at %s, want %q", got.Raw, c.state, c.choice)
			}
			rewritten = set(t, rewritten, c.state, `{"`+c.choice+`":{}}`)
		}
		got, want := k.mustRead(t, 0, attributes), k.mustRead(t, k.current(), rewritten)
		if !got.Equal(want) {
			diff, err := want.Diff(got)
			t.Errorf("the upgraded state differs: %v %v", diff, err)
		}

		// The objects mean to the API what the strings meant.
		body := k.sent(t, tfsdk.State{Schema: k.schema(context.Background()), Raw: got})
		sends := maps.Clone(k.sends)
		if sends == nil {
			sends = map[string]string{}
		}
		for _, c := range k.saved {
			if c.sent != "" {
				sends[c.sent+".type"] = c.choice
			}
		}
		for path, want := range sends {
			if got := gjson.GetBytes(body, path).String(); got != want {
				t.Errorf("%s is %q, want %q, in %s", path, got, want, body)
			}
		}
		// Without its saved value the resource would read as protected, and
		// Terraform would refuse to destroy it.
		if saved := gjson.Get(attributes, "deletion_protection"); saved.Exists() {
			v, _, err := tftypes.WalkAttributePath(got, tftypes.NewAttributePath().WithAttributeName("deletion_protection"))
			if err != nil || !tftypes.NewValue(tftypes.Bool, saved.Bool()).Equal(v.(tftypes.Value)) {
				t.Errorf("deletion_protection is %v, want %v (%v)", v, saved.Bool(), err)
			}
		}
	})
}

// A saved value that this version does not know stops the plan where a
// configuration can set it. Where only the API sets it, it reads as what a
// refresh saves for such a value: an object that makes no choice.
func TestFromStrings_unknownValue(t *testing.T) {
	eachKind(t, func(t *testing.T, k kind) {
		for _, unknown := range k.saved {
			t.Run(unknown.state, func(t *testing.T) {
				t.Parallel()
				saved := set(t, k.savedState(t), unknown.state, `"sometimes"`)
				if unknown.sent != "" {
					if detail := k.mustFail(t, saved); !strings.Contains(detail, ` is "sometimes"`) {
						t.Errorf("the error does not name the value:\n%s", detail)
					}
					return
				}
				rewritten := saved
				for _, c := range k.saved {
					rewritten = set(t, rewritten, c.state, `{"`+c.choice+`":{}}`)
				}
				got, want := k.mustRead(t, 0, saved), k.mustRead(t, k.current(), set(t, rewritten, unknown.state, `{}`))
				if !got.Equal(want) {
					diff, err := want.Diff(got)
					t.Errorf("the upgraded state differs: %v %v", diff, err)
				}
			})
		}
	})
}

// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package toolpolicy_test

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/tidwall/gjson"

	"github.com/anthropics/terraform-provider-anthropic/internal"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_agent"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_bedrock_agent"
	"github.com/anthropics/terraform-provider-anthropic/internal/toolpolicy"
)

// But for the tests that call PlanDefaults themselves, every plan below is made
// by the whole provider, the way Terraform asks for one, and every response is
// read by the resource itself. So these tests also fail if the resource stops
// filling in the defaults or its schema moves them.
var provider = providerserver.NewProtocol6(internal.NewProvider("test")())()

// agentKind is a resource whose tools have permission policies.
type agentKind struct {
	typeName string
	schema   func(context.Context) schema.Schema
	resource func() resource.Resource
	// written, saved and returned are an agent's configuration, its state and
	// the API's response, with %[1]s where the items of `tools` go and %[2]s
	// where `mcp_servers` does.
	written, saved, returned string
}

// filled is a template with tools in it. An MCP toolset among them has to name
// a server that the agent declares, so servers goes in with one.
func filled(template string, tools []string, servers string) []byte {
	items := strings.Join(tools, ",")
	if !strings.Contains(items, "mcp_toolset") {
		servers = ""
	}
	return fmt.Appendf(nil, template, items, servers)
}

var (
	betaAgent = agentKind{
		typeName: "anthropic_beta_agent", schema: beta_agent.ResourceSchema, resource: beta_agent.NewResource,
		written: `{"name":"helper","deletion_protection":false,"model":{"id":"claude-sonnet-5"},"tools":[%[1]s]%[2]s}`,
		saved: `{"name":"helper","deletion_protection":false,"model":{"id":"claude-sonnet-5","speed":"standard"},"tools":[%[1]s]%[2]s,
			"id":"agent_1","version":2,"execution_identity":{"service_account":{}},"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-02T00:00:00Z"}`,
		returned: `{"type":"agent","name":"helper","model":{"id":"claude-sonnet-5","speed":"standard"},"tools":[%[1]s]%[2]s,
			"id":"agent_1","version":3,"execution_identity":{"type":"service_account"},"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-03T00:00:00Z"}`,
	}
	betaBedrockAgent = agentKind{
		typeName: "anthropic_beta_bedrock_agent", schema: beta_bedrock_agent.ResourceSchema,
		written: `{"name":"helper","deletion_protection":false,"model":{"id":"us.anthropic.claude-sonnet-5-5"},"tools":[%[1]s],
			"execution_identity":{"aws_role":{"role_arn":"arn:aws:iam::111122223333:role/ExampleAgentRole"}}}`,
		saved: `{"name":"helper","deletion_protection":false,"model":{"id":"us.anthropic.claude-sonnet-5-5","speed":"standard"},"tools":[%[1]s],
			"execution_identity":{"aws_role":{"role_arn":"arn:aws:iam::111122223333:role/ExampleAgentRole"}},
			"id":"agent_1","version":2,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-02T00:00:00Z"}`,
	}
)

func (k agentKind) typ() tftypes.Type {
	ctx := context.Background()
	return k.schema(ctx).Type().TerraformType(ctx)
}

func (k agentKind) absent() tftypes.Value { return tftypes.NewValue(k.typ(), nil) }

// agent fills tools into k.written or k.saved. What the JSON leaves out is
// null, and each of the places in notKnown holds a value not known until apply.
func (k agentKind) agent(t *testing.T, template string, tools []string, notKnown ...string) tftypes.Value {
	t.Helper()
	servers := `,"mcp_servers":[{"url":{"name":"docs","url":"https://mcp.example.com"}}]`
	agent, err := tfprotov6.RawState{JSON: filled(template, tools, servers)}.Unmarshal(k.typ())
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	agent, err = tftypes.Transform(agent, func(at *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if slices.ContainsFunc(notKnown, func(place string) bool { return at.Equal(path(place)) }) {
			found++
			return tftypes.NewValue(v.Type(), tftypes.UnknownValue), nil
		}
		return v, nil
	})
	if err != nil || found != len(notKnown) {
		t.Fatalf("found %d of the places %q: %v", found, notKnown, err)
	}
	return agent
}

// plan is the provider's plan to take an agent from state to config. Terraform
// proposes the configuration with state's values for what only the API sets,
// which the provider plans again for itself whenever anything else changes.
func (k agentKind) plan(t *testing.T, state, config tftypes.Value) tftypes.Value {
	t.Helper()
	return k.planProposed(t, state, config, config)
}

func (k agentKind) planProposed(t *testing.T, state, config, proposed tftypes.Value) tftypes.Value {
	t.Helper()
	encode := func(v tftypes.Value) *tfprotov6.DynamicValue {
		encoded, err := tfprotov6.NewDynamicValue(k.typ(), v)
		if err != nil {
			t.Fatal(err)
		}
		return &encoded
	}
	resp, err := provider.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName: k.typeName, PriorState: encode(state), ProposedNewState: encode(proposed), Config: encode(config),
	})
	if err != nil || len(resp.Diagnostics) != 0 || len(resp.RequiresReplace) != 0 {
		t.Fatalf("plan: %v %+v", err, resp)
	}
	planned, err := resp.PlannedState.Unmarshal(k.typ())
	if err != nil {
		t.Fatal(err)
	}
	return planned
}

// api is an agent resource and the API that it talks to, which answers every
// request with one agent.
type api struct {
	t      *testing.T
	schema schema.Schema
	resource.Resource
	// sent and betas are the body and the `anthropic-beta` values of the last request.
	sent  string
	betas []string
}

// returning starts an API whose agent has these tools.
func (k agentKind) returning(t *testing.T, tools ...string) *api {
	t.Helper()
	a := &api{t: t, schema: k.schema(context.Background()), Resource: k.resource()}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		a.sent, a.betas = string(body), r.Header.Values("anthropic-beta")
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write(filled(k.returned, tools, `,"mcp_servers":[{"type":"url","name":"docs","url":"https://mcp.example.com"}]`))
	}))
	t.Cleanup(server.Close)
	client := anthropic.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("key"), option.WithMaxRetries(0))
	var configured resource.ConfigureResponse
	a.Resource.(resource.ResourceWithConfigure).Configure(context.Background(), resource.ConfigureRequest{ProviderData: &client}, &configured)
	a.saved(tfsdk.State{}, configured.Diagnostics)
	return a
}

// saved is the state that an operation left.
func (a *api) saved(state tfsdk.State, diags diag.Diagnostics) tftypes.Value {
	a.t.Helper()
	if len(diags) != 0 {
		a.t.Fatal(diags)
	}
	return state.Raw
}

func (a *api) create(planned tftypes.Value) tftypes.Value {
	a.t.Helper()
	resp := resource.CreateResponse{State: tfsdk.State{Raw: tftypes.NewValue(planned.Type(), nil), Schema: a.schema}}
	a.Create(context.Background(), resource.CreateRequest{Plan: tfsdk.Plan{Raw: planned, Schema: a.schema}}, &resp)
	return a.saved(resp.State, resp.Diagnostics)
}

func (a *api) update(state, planned tftypes.Value) tftypes.Value {
	a.t.Helper()
	prior := tfsdk.State{Raw: state, Schema: a.schema}
	resp := resource.UpdateResponse{State: prior}
	a.Update(context.Background(), resource.UpdateRequest{Plan: tfsdk.Plan{Raw: planned, Schema: a.schema}, State: prior}, &resp)
	return a.saved(resp.State, resp.Diagnostics)
}

func (a *api) read(state tftypes.Value) tftypes.Value {
	a.t.Helper()
	prior := tfsdk.State{Raw: state, Schema: a.schema}
	resp := resource.ReadResponse{State: prior}
	a.Read(context.Background(), resource.ReadRequest{State: prior}, &resp)
	return a.saved(resp.State, resp.Diagnostics)
}

// imported is the state after an import. Terraform reads what it has imported
// before it saves it.
func (a *api) imported(absent tftypes.Value) tftypes.Value {
	a.t.Helper()
	resp := resource.ImportStateResponse{State: tfsdk.State{Raw: absent, Schema: a.schema}}
	a.Resource.(resource.ResourceWithImportState).ImportState(context.Background(), resource.ImportStateRequest{ID: "agent_1"}, &resp)
	return a.read(a.saved(resp.State, resp.Diagnostics))
}

// path reads a place such as "tools.0.custom.name".
func path(place string) *tftypes.AttributePath {
	at := tftypes.NewAttributePath()
	for step := range strings.SplitSeq(place, ".") {
		if index, err := strconv.Atoi(step); err == nil {
			at = at.WithElementKeyInt(index)
		} else {
			at = at.WithAttributeName(step)
		}
	}
	return at
}

const knownAfterApply = "(known after apply)"

// show writes the value at a place the way the policies below are written: as
// JSON with nulls left out.
func show(t *testing.T, agent tftypes.Value, place string) string {
	t.Helper()
	found, _, err := tftypes.WalkAttributePath(agent, path(place))
	if err != nil {
		t.Fatalf("%s: %v", place, err)
	}
	return shown(t, found.(tftypes.Value))
}

func shown(t *testing.T, v tftypes.Value) string {
	t.Helper()
	if !v.IsKnown() {
		return knownAfterApply
	}
	if v.IsNull() {
		return "null"
	}
	var (
		attributes map[string]tftypes.Value
		items      []tftypes.Value
		yes        bool
		text       string
		set        []string
	)
	switch {
	case v.As(&yes) == nil:
		return strconv.FormatBool(yes)
	case v.As(&text) == nil:
		return strconv.Quote(text)
	case v.As(&items) == nil:
		for _, item := range items {
			set = append(set, shown(t, item))
		}
		return "[" + strings.Join(set, ",") + "]"
	case v.As(&attributes) != nil:
		t.Fatalf("cannot show %s", v)
	}
	for name, attribute := range attributes {
		if !attribute.IsNull() {
			set = append(set, strconv.Quote(name)+":"+shown(t, attribute))
		}
	}
	slices.Sort(set)
	return "{" + strings.Join(set, ",") + "}"
}

func expect(t *testing.T, what string, agent tftypes.Value, want map[string]string) {
	t.Helper()
	for place, want := range want {
		if got := show(t, agent, place); got != want {
			t.Errorf("%s %s:\n got  %s\n want %s", what, place, got, want)
		}
	}
}

const (
	allow = `{"always_allow":{}}`
	ask   = `{"always_ask":{}}`
	auto  = `{"auto":{}}`

	tool0   = "tools.0.custom"
	policy0 = "tools.0.custom.permission_policy"
	policy1 = "tools.1.custom.permission_policy"
)

// custom is a custom tool. An empty policy leaves `permission_policy` out.
func custom(name, description, policy string) string {
	if policy == "" {
		policy = "null"
	}
	return fmt.Sprintf(`{"custom":{"name":%q,"description":%q,"input_schema":"{\"type\":\"object\"}","permission_policy":%s}}`, name, description, policy)
}

func weather(policy string) string {
	return custom("get_weather", "Look up the weather for a city.", policy)
}

// edited is weather with another description.
func edited(policy string) string {
	return custom("get_weather", "Look up the weather for a city or a region.", policy)
}

// renamed is weather with another name.
func renamed(policy string) string {
	return custom("get_forecast", "Look up the weather for a city.", policy)
}

func clock(policy string) string {
	return custom("get_time", "Tell the time in a city.", policy)
}

// returnedWeather is weather as the API returns it. An empty policy leaves
// `permission_policy` out.
func returnedWeather(policy string) string {
	if policy != "" {
		policy = `,"permission_policy":` + policy
	}
	return `{"type":"custom","name":"get_weather","description":"Look up the weather for a city.","input_schema":{"type":"object"}` + policy + `}`
}

// toolsetKind is a kind of toolset, with its default policy and another one.
type toolsetKind struct {
	name, byDefault, other string
	// written is a toolset, with %s for its `default_config` and its `configs`,
	// and tool is a tool in `configs`, with %s for its settings. returned and
	// returnedTool are the same in the API's response.
	written, tool, returned, returnedTool string
	// toolPolicy is where the toolset has the policy of the first tool in `configs`.
	toolPolicy string
}

// toolEnabled is where the toolset has `enabled` of the first tool in `configs`.
func (k toolsetKind) toolEnabled() string {
	return strings.Replace(k.toolPolicy, "permission_policy", "enabled", 1)
}

var toolsetKinds = []toolsetKind{{
	name: "agent_toolset_20260401", byDefault: allow, other: ask, toolPolicy: "configs.0.bash.permission_policy",
	written: `{"agent_toolset_20260401":{"default_config":%s,"configs":%s}}`, tool: `{"bash":{%s}}`,
	returned: `{"type":"agent_toolset_20260401","default_config":%s,"configs":%s}`, returnedTool: `{"type":"bash","name":"bash",%s}`,
}, {
	name: "mcp_toolset", byDefault: ask, other: allow, toolPolicy: "configs.0.permission_policy",
	written: `{"mcp_toolset":{"mcp_server_name":"docs","default_config":%s,"configs":%s}}`, tool: `{"name":"search",%s}`,
	returned: `{"type":"mcp_toolset","mcp_server_name":"docs","default_config":%s,"configs":%s}`, returnedTool: `{"name":"search",%s}`,
}}

const (
	defaultConfig = "default_config"
	defaultPolicy = "default_config.permission_policy"
	configs       = "configs"
)

// at is a place in a toolset that is the item of `tools` at index.
func (k toolsetKind) at(index int, place string) string {
	return strings.TrimSuffix(fmt.Sprintf("tools.%d.%s.%s", index, k.name, place), ".")
}

// settings are what a `default_config` and a tool in `configs` both have. An
// empty one is left out.
func settings(enabled, policy string) string {
	return fmt.Sprintf(`"enabled":%s,"permission_policy":%s`, cmp.Or(enabled, "null"), cmp.Or(policy, "null"))
}

// forAll is a `default_config`: the settings of the tools that `configs` says nothing else about.
func forAll(enabled, policy string) string { return "{" + settings(enabled, policy) + "}" }

// lists is a `configs` that lists one tool.
func (k toolsetKind) lists(enabled, policy string) string {
	return "[" + fmt.Sprintf(k.tool, settings(enabled, policy)) + "]"
}

// toolset is a toolset with the `default_config` forAll and the `configs` listed.
// An empty one is left out.
func (k toolsetKind) toolset(forAll, listed string) string {
	return fmt.Sprintf(k.written, cmp.Or(forAll, "null"), cmp.Or(listed, "null"))
}

// holding is a toolset in state, which holds every setting.
func (k toolsetKind) holding(policy, toolPolicy string) string {
	return k.toolset(forAll("true", policy), k.lists("true", toolPolicy))
}

// returning is holding as the API returns it. An empty policy is left out.
func (k toolsetKind) returning(policy, toolPolicy string) string {
	returned := map[string]string{allow: `{"type":"always_allow"}`, ask: `{"type":"always_ask"}`, auto: `{"type":"auto"}`}
	return fmt.Sprintf(k.returned, forAll("true", returned[policy]), "["+fmt.Sprintf(k.returnedTool, settings("true", returned[toolPolicy]))+"]")
}

func TestPlannedPolicies(t *testing.T) {
	type policies = map[string]string
	type plan struct {
		name string
		// saved is nil where there is no agent yet.
		saved, written []string
		// notKnown are the places in the configuration that hold a value not
		// known until apply.
		notKnown []string
		// want is the planned value at each place.
		want policies
	}
	cases := []plan{
		{name: "a new agent", written: []string{weather(""), clock(ask)}, want: policies{policy0: allow, policy1: ask}},
		{name: "a new tool", saved: []string{weather(allow)}, written: []string{weather(""), clock("")}, want: policies{policy0: allow, policy1: allow}},
		{name: "no saved policy", saved: []string{weather("")}, written: []string{weather("")}, want: policies{policy0: allow}},

		{name: "an untouched tool that asks", saved: []string{weather(ask)}, written: []string{weather("")}, want: policies{policy0: allow}},
		{name: "an edited tool that asks", saved: []string{weather(ask)}, written: []string{edited("")}, want: policies{policy0: allow}},
		{name: "a renamed tool that asks", saved: []string{weather(ask)}, written: []string{renamed("")}, want: policies{policy0: allow}},
		{name: "a moved tool that asks", saved: []string{weather(ask)}, written: []string{clock(""), weather("")}, want: policies{policy0: allow, policy1: allow}},
		{name: "an untouched tool on auto", saved: []string{weather(auto)}, written: []string{weather("")}, want: policies{policy0: allow}},
		{name: "an edited tool on auto", saved: []string{weather(auto)}, written: []string{edited("")}, want: policies{policy0: allow}},
		{name: "a renamed tool on auto", saved: []string{weather(auto)}, written: []string{renamed("")}, want: policies{policy0: allow}},
		{name: "a moved tool on auto", saved: []string{clock(allow), weather(auto)}, written: []string{weather("")}, want: policies{policy0: allow}},
		{name: "reordered tools", saved: []string{weather(ask), clock(auto)}, written: []string{clock(""), weather("")}, want: policies{policy0: allow, policy1: allow}},

		{name: "a written policy wins", saved: []string{weather(allow)}, written: []string{weather(ask)}, want: policies{policy0: ask}},
		{name: "a written default wins", saved: []string{weather(ask)}, written: []string{edited(allow)}, want: policies{policy0: allow}},
		{name: "each tool goes by its own configuration", saved: []string{weather(ask), clock(ask)}, written: []string{weather(""), clock(ask)}, want: policies{policy0: allow, policy1: ask}},
		{
			name:  "a written policy not known until apply",
			saved: []string{weather(ask)}, written: []string{weather("")}, notKnown: []string{policy0},
			want: policies{policy0: knownAfterApply},
		},
		{
			name:  "a name not known until apply",
			saved: []string{weather(ask)}, written: []string{weather("")}, notKnown: []string{tool0 + ".name"},
			want: policies{policy0: allow},
		},
		{
			name:  "a tool not known until apply",
			saved: []string{weather(ask)}, written: []string{weather(""), clock("")}, notKnown: []string{tool0},
			want: policies{tool0: knownAfterApply, policy1: allow},
		},
		{
			name:  "a list item not known until apply",
			saved: []string{weather(ask)}, written: []string{weather("")}, notKnown: []string{"tools.0"},
			want: policies{"tools.0": knownAfterApply},
		},
		{
			name:  "a list of tools not known until apply",
			saved: []string{weather(ask)}, written: []string{weather("")}, notKnown: []string{"tools"},
			want: policies{"tools": knownAfterApply},
		},

		{name: "auto on a new agent", written: []string{weather(auto)}, want: policies{policy0: auto}},
		{name: "auto over another policy", saved: []string{weather(ask)}, written: []string{weather(auto)}, want: policies{policy0: auto}},
		{name: "auto on an edited tool", saved: []string{weather(auto)}, written: []string{edited(auto)}, want: policies{policy0: auto}},
		{
			name:  "auto not known until apply",
			saved: []string{weather(auto)}, written: []string{weather(auto)}, notKnown: []string{policy0 + ".auto"},
			want: policies{policy0: `{"auto":` + knownAfterApply + `}`},
		},
	}
	for _, k := range toolsetKinds {
		// The state after both policies were set outside Terraform, and three
		// configurations that write neither.
		changed := []string{k.holding(k.other, k.other)}
		bare, listing, disabled := k.toolset("", ""), k.toolset("", k.lists("", "")), k.toolset(forAll("false", ""), k.lists("false", ""))
		both := func(index int, policy string) policies {
			return policies{k.at(index, defaultPolicy): policy, k.at(index, k.toolPolicy): policy}
		}
		for _, c := range []plan{
			{name: "new", written: []string{bare}, want: policies{
				k.at(0, defaultConfig): `{"enabled":` + knownAfterApply + `,"permission_policy":` + k.byDefault + `}`, k.at(0, configs): knownAfterApply,
			}},
			{name: "new with other settings", written: []string{disabled}, want: both(0, k.byDefault)},
			{name: "untouched", saved: changed, written: []string{listing}, want: policies{
				k.at(0, defaultConfig): forAll("true", k.byDefault), k.at(0, k.toolPolicy): k.byDefault,
			}},
			{name: "edited", saved: changed, written: []string{disabled}, want: both(0, k.byDefault)},
			{name: "moved", saved: changed, written: []string{weather(""), listing}, want: both(1, k.byDefault)},
			{name: "with a tool that only state lists", saved: changed, written: []string{bare}, want: policies{
				k.at(0, defaultPolicy): k.byDefault, k.at(0, k.toolPolicy): k.other,
			}},
			{name: "with a tool that only state lists and a written policy", saved: []string{k.holding(auto, k.other)}, written: []string{k.toolset(forAll("", auto), "")}, want: policies{
				k.at(0, defaultPolicy): auto, k.at(0, k.toolPolicy): k.other,
			}},
			{name: "edited with a tool that only state lists", saved: changed, written: []string{k.toolset(forAll("false", ""), "")}, want: policies{
				k.at(0, defaultPolicy): k.byDefault, k.at(0, configs): knownAfterApply,
			}},
			{name: "moved with a tool that only state lists", saved: changed, written: []string{weather(""), bare}, want: policies{
				k.at(1, defaultPolicy): k.byDefault, k.at(1, configs): knownAfterApply,
			}},

			{name: "written policies win", saved: []string{k.holding(k.byDefault, k.byDefault)}, written: []string{k.toolset(forAll("", k.other), k.lists("", auto))}, want: policies{
				k.at(0, defaultPolicy): k.other, k.at(0, k.toolPolicy): auto,
			}},
			{name: "written defaults win", saved: changed, written: []string{k.toolset(forAll("", k.byDefault), k.lists("", k.byDefault))}, want: both(0, k.byDefault)},
			{name: "a listed tool has the written policy of its toolset", saved: changed, written: []string{k.toolset(forAll("", auto), k.lists("", ""))}, want: both(0, auto)},
			{
				name:  "a policy not known until apply",
				saved: changed, written: []string{k.toolset(forAll("", ""), k.lists("", ""))}, notKnown: []string{k.at(0, defaultPolicy)},
				want: both(0, knownAfterApply),
			},
			{
				name:  "a default_config not known until apply",
				saved: changed, written: []string{listing}, notKnown: []string{k.at(0, defaultConfig)},
				want: policies{k.at(0, defaultConfig): knownAfterApply, k.at(0, k.toolPolicy): knownAfterApply},
			},
			{
				name:  "a listed tool's policy not known until apply",
				saved: changed, written: []string{listing}, notKnown: []string{k.at(0, k.toolPolicy)},
				want: policies{k.at(0, defaultPolicy): k.byDefault, k.at(0, k.toolPolicy): knownAfterApply},
			},
			{
				name:  "configs not known until apply",
				saved: changed, written: []string{bare}, notKnown: []string{k.at(0, configs)},
				want: policies{k.at(0, defaultPolicy): k.byDefault, k.at(0, configs): knownAfterApply},
			},
			{
				name:  "not known until apply",
				saved: changed, written: []string{bare}, notKnown: []string{k.at(0, "")},
				want: policies{k.at(0, ""): knownAfterApply},
			},
		} {
			c.name = k.name + " " + c.name
			cases = append(cases, c)
		}
	}
	t.Parallel()
	k := betaAgent
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			state := k.absent()
			if c.saved != nil {
				state = k.agent(t, k.saved, c.saved)
			}
			expect(t, "planned", k.plan(t, state, k.agent(t, k.written, c.written, c.notKnown...)), c.want)
		})
	}
}

// Where the configuration has not changed, Terraform proposes the state as it
// is, and a provider that plans no other change is not asked to apply.
func TestAPolicySetOutsideTerraformIsAChangeOfItsOwn(t *testing.T) {
	t.Parallel()
	k := betaAgent
	for _, saved := range []string{ask, auto} {
		state := k.agent(t, k.saved, []string{weather(saved)})
		planned := k.planProposed(t, state, k.agent(t, k.written, []string{weather("")}), state)
		// The update changes the last two, so neither can be planned from state.
		expect(t, "over "+saved+" planned", planned, map[string]string{policy0: allow, "version": knownAfterApply, "updated_at": knownAfterApply})
	}
	for _, toolset := range toolsetKinds {
		state := k.agent(t, k.saved, []string{toolset.holding(toolset.other, toolset.other)})
		// The configuration lists the tool, or leaves `configs` out.
		for listed, toolPolicy := range map[string]string{toolset.lists("", ""): toolset.byDefault, "": toolset.other} {
			planned := k.planProposed(t, state, k.agent(t, k.written, []string{toolset.toolset("", listed)}), state)
			expect(t, toolset.name+" planned", planned, map[string]string{
				toolset.at(0, defaultPolicy): toolset.byDefault, toolset.at(0, toolset.toolPolicy): toolPolicy,
				"version": knownAfterApply, "updated_at": knownAfterApply,
			})
		}
	}
}

func TestTheDefaultsPlanNoChangeOnceSaved(t *testing.T) {
	t.Parallel()
	k := betaAgent
	// The toolsets list their tool, or leave `configs` out.
	for _, lists := range []bool{true, false} {
		saved, written := []string{weather(allow), clock(auto)}, []string{weather(""), clock(auto)}
		for _, toolset := range toolsetKinds {
			listed := ""
			if lists {
				listed = toolset.lists("", "")
			}
			saved = append(saved, toolset.toolset(forAll("true", toolset.byDefault), toolset.lists("false", toolset.byDefault)))
			written = append(written, toolset.toolset("", listed))
		}
		state := k.agent(t, k.saved, saved)
		config := k.agent(t, k.written, written)
		for name, proposed := range map[string]tftypes.Value{"the state": state, "the configuration": config} {
			if planned := k.planProposed(t, state, config, proposed); !planned.Equal(state) {
				t.Errorf("proposed %s: planned %s", name, planned)
			}
		}
	}
}

// A tool has no default where the configuration leaves the whole `configs` out.
// So a tool that someone turned off there outside Terraform, and gave a policy,
// stays off and keeps that policy.
func TestAToolThatOnlyStateListsKeepsItsPolicyAndOtherSettings(t *testing.T) {
	t.Parallel()
	k := betaAgent
	for _, toolset := range toolsetKinds {
		holding := func(policy string) tftypes.Value {
			return k.agent(t, k.saved, []string{toolset.toolset(forAll("false", policy), toolset.lists("false", toolset.other))})
		}
		state, config := holding(toolset.other), k.agent(t, k.written, []string{toolset.toolset("", "")})
		planned := k.planProposed(t, state, config, state)
		want := map[string]string{"tools": show(t, holding(toolset.byDefault), "tools")}
		expect(t, toolset.name+" planned", planned, want)

		a := k.returning(t, toolset.returning(toolset.byDefault, toolset.other))
		saved := a.update(state, planned)
		expect(t, toolset.name+" saved", saved, want)
		sent := gjson.Get(a.sent, "tools.0.configs.0")
		if policy := fmt.Sprintf(`{%q:{}}`, sent.Get("permission_policy.type").String()); sent.Get("enabled").String() != "false" || policy != toolset.other {
			t.Errorf("%s sent the tool %s", toolset.name, sent)
		}
		if again := k.planProposed(t, saved, config, saved); !again.Equal(saved) {
			t.Errorf("%s then planned %s", toolset.name, again)
		}

		// Nor does the tool take a policy that the configuration writes for its toolset.
		for _, written := range []string{toolset.byDefault, auto} {
			state, config := holding(written), k.agent(t, k.written, []string{toolset.toolset(forAll("", written), "")})
			if planned := k.planProposed(t, state, config, state); !planned.Equal(state) {
				t.Errorf("%s under a written %s planned %s", toolset.name, written, planned)
			}
		}
	}
}

// Terraform plans again during the apply, once it knows every value, and fails
// the apply if a value the first plan showed as known has changed.
func TestThePlanMadeDuringTheApplyAgreesWithTheFirst(t *testing.T) {
	t.Parallel()
	agrees(t, []string{weather(ask), clock(auto)}, []string{clock(auto), edited("")}, map[string]string{policy0: auto, policy1: allow},
		"name", "tools", "tools.0", "tools.1", tool0, tool0+".name", policy0, policy0+".auto",
		"tools.1.custom", "tools.1.custom.name", "tools.1.custom.description", "tools.1.custom.input_schema", policy1)
	for _, k := range toolsetKinds {
		// What is not known at first turns out to be a policy, or to be left out.
		for written, want := range map[string]string{auto: auto, "": k.byDefault} {
			agrees(t, []string{k.holding(k.other, k.other)}, []string{k.toolset(forAll("true", written), k.lists("true", ""))},
				map[string]string{k.at(0, defaultPolicy): want, k.at(0, k.toolPolicy): want},
				"name", "tools", "tools.0", k.at(0, ""), k.at(0, defaultConfig), k.at(0, defaultConfig+".enabled"), k.at(0, defaultPolicy),
				k.at(0, configs), k.at(0, configs+".0"), k.at(0, k.toolPolicy), k.at(0, k.toolEnabled()))
			// The same where only state lists the tool, which keeps its policy.
			agrees(t, []string{k.holding(cmp.Or(written, k.other), k.other)}, []string{k.toolset(forAll("true", written), "")},
				map[string]string{k.at(0, defaultPolicy): want, k.at(0, k.toolPolicy): k.other},
				"name", k.at(0, defaultConfig), k.at(0, defaultPolicy), k.at(0, configs))
		}
		// A policy that turns out to edit such a toolset leaves `configs` not known, which it was at first too.
		agrees(t, []string{k.holding(k.other, k.other)}, []string{k.toolset(forAll("true", auto), "")},
			map[string]string{k.at(0, defaultPolicy): auto, k.at(0, configs): knownAfterApply},
			"name", k.at(0, defaultConfig), k.at(0, defaultConfig+".enabled"), k.at(0, defaultPolicy), k.at(0, configs))
	}
}

// agrees plans an agent from saved to written, which has to plan want. Then it
// checks that plan against each one made while one of notKnown is not known.
func agrees(t *testing.T, saved, written []string, want map[string]string, notKnown ...string) {
	t.Helper()
	k := betaAgent
	state := k.agent(t, k.saved, saved)
	second := k.plan(t, state, k.agent(t, k.written, written))
	expect(t, "planned", second, want)
	for _, notKnown := range notKnown {
		first := k.plan(t, state, k.agent(t, k.written, written, notKnown))
		// second, without what first did not know.
		compared, err := tftypes.Transform(second, func(at *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
			if was, _, err := tftypes.WalkAttributePath(first, at); err == nil && !was.(tftypes.Value).IsKnown() {
				return tftypes.NewValue(v.Type(), tftypes.UnknownValue), nil
			}
			return v, nil
		})
		if err != nil || !compared.Equal(first) {
			t.Errorf("while %s is not known: %v\n planned %s\n then    %s", notKnown, err, first, second)
		}
	}
}

// PlanDefaults does not count on what planned the policy before it: one kept
// from state could differ from the one planned during the apply.
func TestAListedToolsPolicyIsNotKnownWhileThatOfItsToolsetIsNot(t *testing.T) {
	t.Parallel()
	k := betaAgent
	for _, toolset := range toolsetKinds {
		config := k.agent(t, k.written, []string{toolset.toolset(forAll("", ""), toolset.lists("", ""))}, toolset.at(0, defaultPolicy))
		resp := resource.ModifyPlanResponse{Plan: tfsdk.Plan{Raw: k.agent(t, k.saved, []string{toolset.holding(toolset.other, toolset.other)})}}
		toolpolicy.PlanDefaults(resource.ModifyPlanRequest{Config: tfsdk.Config{Raw: config}}, &resp)
		expect(t, "planned", resp.Plan.Raw, map[string]string{toolset.at(0, toolset.toolPolicy): knownAfterApply})
	}
}

// A kind of toolset that the API adds has no default here until it is given one.
// Only the agent on Amazon Bedrock has such a kind today.
func TestAnotherKindOfToolsetIsLeftAsPlanned(t *testing.T) {
	t.Parallel()
	k := betaBedrockAgent
	tools := []string{`{"memory_toolset_20261030":{"configs":[{"name":"memory_list"}]}}`, `{"memory_toolset_20261030":{}}`}
	planned := k.agent(t, k.saved, tools, "tools.0.memory_toolset_20261030.default_config", "tools.1.memory_toolset_20261030.configs")
	resp := resource.ModifyPlanResponse{Plan: tfsdk.Plan{Raw: planned}}
	toolpolicy.PlanDefaults(resource.ModifyPlanRequest{Config: tfsdk.Config{Raw: k.agent(t, k.written, tools)}}, &resp)
	if len(resp.Diagnostics) != 0 || !resp.Plan.Raw.Equal(planned) {
		t.Errorf("planned %s: %v", resp.Plan.Raw, resp.Diagnostics)
	}
}

// A policy that the API adds elsewhere in a toolset has no default here until it
// is given one. No toolset has such a policy today.
func TestAnotherPolicyInAToolsetIsLeftAsPlanned(t *testing.T) {
	t.Parallel()
	object := func(name string, v tftypes.Value) tftypes.Value {
		return tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{name: v.Type()}}, map[string]tftypes.Value{name: v})
	}
	agent := func(policy any) tftypes.Value {
		tool := object("mcp_toolset", object("added_later", object("permission_policy", tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}, policy))))
		return object("tools", tftypes.NewValue(tftypes.List{ElementType: tool.Type()}, []tftypes.Value{tool}))
	}
	resp := resource.ModifyPlanResponse{Plan: tfsdk.Plan{Raw: agent(tftypes.UnknownValue)}}
	toolpolicy.PlanDefaults(resource.ModifyPlanRequest{Config: tfsdk.Config{Raw: agent(nil)}}, &resp)
	if len(resp.Diagnostics) != 0 || !resp.Plan.Raw.Equal(agent(tftypes.UnknownValue)) {
		t.Errorf("planned %s: %v", resp.Plan.Raw, resp.Diagnostics)
	}
}

// withSkills is an agent whose one MCP server has these skills.
func withSkills(t *testing.T, template, skills string) tftypes.Value {
	t.Helper()
	servers := `,"mcp_servers":[{"url":{"name":"docs","url":"https://mcp.example.com","skills":` + skills + `}}]`
	return betaAgent.agent(t, strings.Replace(template, "%[2]s", servers, 1), []string{`{"mcp_toolset":{"mcp_server_name":"docs"}}`})
}

const allowedSkills = `{"enabled":{"default_config":{"permission_policy":` + allow + `}}}`

func TestARemovedSkillsPolicyGoesBackToAsking(t *testing.T) {
	planned := betaAgent.plan(t, withSkills(t, betaAgent.saved, allowedSkills), withSkills(t, betaAgent.written, `{"enabled":{}}`))
	expect(t, "planned", planned, map[string]string{"mcp_servers.0.url.skills.enabled.default_config.permission_policy": `{"ask_once":{}}`})
}

func TestTheSkillsBetaIsSentOnlyForAnAgentWithSkills(t *testing.T) {
	for skills, want := range map[string]bool{allowedSkills: true, "null": false} {
		state, config := withSkills(t, betaAgent.saved, skills), withSkills(t, betaAgent.written, skills)
		api := betaAgent.returning(t, `{"type":"mcp_toolset","mcp_server_name":"docs"}`)
		check := func(operation string) {
			if got := strings.Contains(strings.Join(api.betas, ","), "managed-agents-mcp-skills-2026-12-18"); got != want {
				t.Errorf("%s with skills %s sent %q", operation, skills, api.betas)
			}
		}
		api.read(state)
		check("read")
		api.update(state, betaAgent.plan(t, state, withSkills(t, betaAgent.written, "null")))
		check("removal")
		api.create(betaAgent.plan(t, betaAgent.absent(), config))
		check("create")
		without := withSkills(t, betaAgent.saved, "null")
		api.update(without, betaAgent.plan(t, without, config))
		check("addition")
	}
}

func TestDisabledSkillsAreSavedOnlyWhereTheyWereWritten(t *testing.T) {
	const place, disabled = "mcp_servers.0.url.skills", `{"disabled":{}}`
	k := betaAgent
	k.returned = strings.Replace(k.returned, "%[2]s", `,"mcp_servers":[{"type":"url","name":"docs","url":"https://mcp.example.com","skills":{"type":"disabled"}}]`, 1)
	api := k.returning(t, `{"type":"mcp_toolset","mcp_server_name":"docs"}`)
	for saved, want := range map[string]string{"null": "null", disabled: disabled, allowedSkills: "null"} {
		expect(t, "read over "+saved, api.read(withSkills(t, k.saved, saved)), map[string]string{place: want})
	}
	expect(t, "imported", api.imported(k.absent()), map[string]string{place: "null"})
}

func TestADestroyPlansNothing(t *testing.T) {
	t.Parallel()
	k := betaAgent
	if planned := k.plan(t, k.agent(t, k.saved, []string{weather(ask)}), k.absent()); !planned.IsNull() {
		t.Errorf("a destroy plans %s", planned)
	}
}

// The plan shows the defaults, so the request has to hold them too.
func TestTheDefaultsAreSent(t *testing.T) {
	t.Parallel()
	k := betaAgent
	a := k.returning(t, returnedWeather(""))
	builtIn, mcp := toolsetKinds[0], toolsetKinds[1]
	state := k.agent(t, k.saved, []string{weather(ask), clock(auto)})
	for _, c := range []struct {
		written []string
		// want is the JSON sent at each place, and empty where nothing is.
		want map[string]string
	}{
		{[]string{weather(""), clock(auto), renamed(ask), builtIn.toolset("", ""), mcp.toolset(forAll("", ""), mcp.lists("", ""))}, map[string]string{
			"tools.0.name": `"get_weather"`, "tools.0.permission_policy": `{"type":"always_allow"}`,
			"tools.1.name": `"get_time"`, "tools.1.permission_policy": `{"type":"auto"}`,
			"tools.2.name": `"get_forecast"`, "tools.2.permission_policy": `{"type":"always_ask"}`,
			"tools.3.default_config.permission_policy": `{"type":"always_allow"}`, "tools.3.configs": "",
			"tools.4.default_config.permission_policy": `{"type":"always_ask"}`, "tools.4.configs.0.permission_policy": `{"type":"always_ask"}`,
		}},
		{[]string{mcp.toolset("", ""), builtIn.toolset(forAll("", auto), builtIn.lists("", ""))}, map[string]string{
			"tools.0.default_config.permission_policy": `{"type":"always_ask"}`, "tools.0.configs": "",
			"tools.1.default_config.permission_policy": `{"type":"auto"}`, "tools.1.configs.0.permission_policy": `{"type":"auto"}`,
		}},
	} {
		config := k.agent(t, k.written, c.written)
		for operation, apply := range map[string]func(){
			"create": func() { a.create(k.plan(t, k.absent(), config)) },
			"update": func() { a.update(state, k.plan(t, state, config)) },
		} {
			apply()
			for at, want := range c.want {
				if got := gjson.Get(a.sent, at).Raw; got != want {
					t.Errorf("the %s sent %s: got %s, want %s in %s", operation, at, got, want, a.sent)
				}
			}
		}
	}
}

func TestSavedPolicies(t *testing.T) {
	cases := []struct {
		name string
		// written is the policy in the configuration, returned is the one in the
		// API's response, and want is the one in state.
		written, returned, want string
	}{
		{"no policy", "", "", allow},
		{"the default policy", "", `{"type":"always_allow"}`, allow},
		{"another policy", ask, `{"type":"always_ask"}`, ask},
		{"auto", auto, `{"type":"auto"}`, auto},
		{"auto with a field that the schema lacks", auto, `{"type":"auto","added_later":{"type":"x"}}`, auto},
	}
	t.Parallel()
	k := betaAgent
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := k.returning(t, returnedWeather(c.returned))
			config := k.agent(t, k.written, []string{weather(c.written)})
			saved := map[string]tftypes.Value{
				"create": a.create(k.plan(t, k.absent(), config)),
				"import": a.imported(k.absent()),
			}
			for _, prior := range []string{"", allow, ask, auto} {
				state := k.agent(t, k.saved, []string{edited(prior)})
				saved["update from "+prior] = a.update(state, k.plan(t, state, config))
				saved["read over "+prior] = a.read(state)
			}
			for operation, state := range saved {
				expect(t, operation+" saved", state, map[string]string{policy0: c.want})
			}
		})
	}
}

func TestSavedToolsetPolicies(t *testing.T) {
	t.Parallel()
	k := betaAgent
	for _, toolset := range toolsetKinds {
		for _, c := range []struct {
			name string
			// returned are the policies of the toolset and of its listed tool in the
			// API's response, and want are the ones in state.
			returned, want [2]string
		}{
			{"other policies", [2]string{toolset.other, auto}, [2]string{toolset.other, auto}},
			{"the defaults", [2]string{toolset.byDefault, toolset.byDefault}, [2]string{toolset.byDefault, toolset.byDefault}},
			{"no policy", [2]string{"", ""}, [2]string{toolset.byDefault, toolset.byDefault}},
			{"no policy on the listed tool", [2]string{auto, ""}, [2]string{auto, auto}},
		} {
			t.Run(toolset.name+" "+c.name, func(t *testing.T) {
				a := k.returning(t, toolset.returning(c.returned[0], c.returned[1]))
				for operation, state := range map[string]tftypes.Value{
					"import": a.imported(k.absent()),
					"read":   a.read(k.agent(t, k.saved, []string{toolset.holding(ask, allow)})),
				} {
					expect(t, operation+" saved", state, map[string]string{toolset.at(0, defaultPolicy): c.want[0], toolset.at(0, toolset.toolPolicy): c.want[1]})
				}
			})
		}
	}
}

// Should the API list tools in a toolset that was sent no `configs`, they are
// saved as returned, and the plan after the next read has no change.
func TestToolsThatOnlyTheAPIListsAreNoChange(t *testing.T) {
	t.Parallel()
	k := betaAgent
	for _, toolset := range toolsetKinds {
		// The API returns the policy of such a tool, or leaves it out.
		for _, returned := range []string{toolset.byDefault, ""} {
			a := k.returning(t, toolset.returning(toolset.byDefault, returned))
			config := k.agent(t, k.written, []string{toolset.toolset("", "")})
			for operation, saved := range map[string]tftypes.Value{
				"create": a.read(a.create(k.plan(t, k.absent(), config))),
				"import": a.imported(k.absent()),
			} {
				want := map[string]string{"tools": show(t, k.agent(t, k.saved, []string{toolset.holding(toolset.byDefault, toolset.byDefault)}), "tools")}
				expect(t, toolset.name+" "+operation+" saved", saved, want)
				expect(t, toolset.name+" "+operation+" then planned", k.planProposed(t, saved, config, saved), want)
			}
		}
	}
}

// A create and an update save the whole plan, and what the API fills in.
func TestPlannedToolsetsAreSaved(t *testing.T) {
	t.Parallel()
	k := betaAgent
	for _, toolset := range toolsetKinds {
		a := k.returning(t, toolset.returning(toolset.byDefault, toolset.byDefault))
		config := k.agent(t, k.written, []string{toolset.toolset("", toolset.lists("", ""))})
		state := k.agent(t, k.saved, []string{weather(ask)})
		for operation, saved := range map[string]tftypes.Value{
			"create": a.create(k.plan(t, k.absent(), config)),
			"update": a.update(state, k.plan(t, state, config)),
		} {
			expect(t, toolset.name+" "+operation+" saved", saved, map[string]string{
				toolset.at(0, defaultConfig): forAll("true", toolset.byDefault), toolset.at(0, toolset.toolPolicy): toolset.byDefault,
			})
		}
	}
}

// The defaults are those of one version of the API, which this value asks for.
func TestTheDefaultsGoWithTheBetaThatIsSent(t *testing.T) {
	t.Parallel()
	k := betaAgent
	a := k.returning(t, returnedWeather(""))
	a.create(k.plan(t, k.absent(), k.agent(t, k.written, []string{weather("")})))
	if want := []string{"managed-agents-2026-04-01"}; !slices.Equal(a.betas, want) {
		t.Errorf("sent the betas %q, want %q: check every default against the API before changing this", a.betas, want)
	}
}

// On Amazon Bedrock the service fills in a policy that the configuration leaves
// out, so the plan names none.
func TestABedrockAgentIsPlannedNoDefault(t *testing.T) {
	t.Parallel()
	k := betaBedrockAgent
	toolset := toolsetKinds[0]
	unfilled := map[string]string{
		policy0: knownAfterApply, policy1: auto,
		toolset.at(2, defaultPolicy): knownAfterApply, toolset.at(2, toolset.toolPolicy): knownAfterApply,
	}
	written := toolset.toolset(forAll("false", ""), toolset.lists("false", ""))
	expect(t, "a create planned", k.plan(t, k.absent(), k.agent(t, k.written, []string{weather(""), clock(auto), written})), unfilled)
	state := k.agent(t, k.saved, []string{weather(ask), clock(ask), toolset.holding(ask, ask)})
	expect(t, "an update planned", k.plan(t, state, k.agent(t, k.written, []string{edited(""), clock(auto), written})), unfilled)
}

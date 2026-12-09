// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package toolpolicy_test

import (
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
)

// Every plan below is made by the whole provider, the way Terraform asks for
// one, and every response is read by the resource itself. So these tests also
// fail if the resource stops filling in the defaults or its schema moves them.
var provider = providerserver.NewProtocol6(internal.NewProvider("test")())()

// agentKind is a resource whose custom tools have a permission policy.
type agentKind struct {
	typeName string
	schema   func(context.Context) schema.Schema
	resource func() resource.Resource
	// written, saved and returned are an agent's configuration, its state and
	// the API's response, with %s where the items of `tools` go.
	written, saved, returned string
}

var (
	betaAgent = agentKind{
		typeName: "anthropic_beta_agent", schema: beta_agent.ResourceSchema, resource: beta_agent.NewResource,
		written: `{"name":"helper","deletion_protection":false,"model":{"id":"claude-sonnet-5"},"tools":[%s]}`,
		saved: `{"name":"helper","deletion_protection":false,"model":{"id":"claude-sonnet-5","speed":"standard"},"tools":[%s],
			"id":"agent_1","version":2,"execution_identity":{"service_account":{}},"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-02T00:00:00Z"}`,
		returned: `{"type":"agent","name":"helper","model":{"id":"claude-sonnet-5","speed":"standard"},"tools":[%s],
			"id":"agent_1","version":3,"execution_identity":{"type":"service_account"},"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-03T00:00:00Z"}`,
	}
	betaBedrockAgent = agentKind{
		typeName: "anthropic_beta_bedrock_agent", schema: beta_bedrock_agent.ResourceSchema,
		written: `{"name":"helper","deletion_protection":false,"model":{"id":"us.anthropic.claude-sonnet-5-5"},"tools":[%s],
			"execution_identity":{"aws_role":{"role_arn":"arn:aws:iam::111122223333:role/ExampleAgentRole"}}}`,
		saved: `{"name":"helper","deletion_protection":false,"model":{"id":"us.anthropic.claude-sonnet-5-5","speed":"standard"},"tools":[%s],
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
	agent, err := tfprotov6.RawState{JSON: fmt.Appendf(nil, template, strings.Join(tools, ","))}.Unmarshal(k.typ())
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
	// sent is the body of the last request.
	sent string
}

// returning starts an API whose agent has these tools.
func (k agentKind) returning(t *testing.T, tools ...string) *api {
	t.Helper()
	a := &api{t: t, schema: k.schema(context.Background()), Resource: k.resource()}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		a.sent = string(body)
		w.Header().Set("content-type", "application/json")
		_, _ = fmt.Fprintf(w, k.returned, strings.Join(tools, ","))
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
	var attributes map[string]tftypes.Value
	if err := v.As(&attributes); err != nil {
		t.Fatal(err)
	}
	var set []string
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

func TestPlannedPolicies(t *testing.T) {
	const (
		toolset      = `{"agent_toolset_20260401":{}}`
		autoToolset  = `{"agent_toolset_20260401":{"default_config":{"permission_policy":` + auto + `}}}`
		savedToolset = `{"agent_toolset_20260401":{"configs":[],"default_config":{"enabled":true,"permission_policy":` + ask + `}}}`
		toolsetPlace = "agent_toolset_20260401.default_config"
	)
	type policies = map[string]string
	cases := []struct {
		name string
		// saved is nil where there is no agent yet.
		saved, written []string
		// notKnown are the places in the configuration that hold a value not
		// known until apply.
		notKnown []string
		// want is the planned value at each place.
		want policies
	}{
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

		{name: "a new toolset", written: []string{toolset, autoToolset}, want: policies{
			"tools.0." + toolsetPlace: knownAfterApply,
			"tools.1." + toolsetPlace: `{"enabled":` + knownAfterApply + `,"permission_policy":` + auto + `}`,
		}},
		{name: "an untouched toolset", saved: []string{savedToolset, weather(ask)}, written: []string{toolset, weather("")}, want: policies{
			"tools.0." + toolsetPlace + ".permission_policy": ask, policy1: allow,
		}},
		{name: "a moved toolset", saved: []string{savedToolset, weather(ask)}, written: []string{weather(""), toolset}, want: policies{
			policy0: allow, "tools.1." + toolsetPlace: knownAfterApply,
		}},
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
}

func TestTheDefaultsPlanNoChangeOnceSaved(t *testing.T) {
	t.Parallel()
	k := betaAgent
	state := k.agent(t, k.saved, []string{weather(allow), clock(auto)})
	config := k.agent(t, k.written, []string{weather(""), clock(auto)})
	for name, proposed := range map[string]tftypes.Value{"the state": state, "the configuration": config} {
		if planned := k.planProposed(t, state, config, proposed); !planned.Equal(state) {
			t.Errorf("proposed %s: planned %s", name, planned)
		}
	}
}

// Terraform plans again during the apply, once it knows every value, and fails
// the apply if a value the first plan showed as known has changed.
func TestThePlanMadeDuringTheApplyAgreesWithTheFirst(t *testing.T) {
	t.Parallel()
	k := betaAgent
	state := k.agent(t, k.saved, []string{weather(ask), clock(auto)})
	written := []string{clock(auto), edited("")}
	second := k.plan(t, state, k.agent(t, k.written, written))
	expect(t, "planned", second, map[string]string{policy0: auto, policy1: allow})
	for _, notKnown := range []string{
		"name", "tools", "tools.0", "tools.1", tool0, tool0 + ".name", policy0, policy0 + ".auto",
		"tools.1.custom", "tools.1.custom.name", "tools.1.custom.description", "tools.1.custom.input_schema", policy1,
	} {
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
	config := k.agent(t, k.written, []string{weather(""), clock(auto), renamed(ask)})
	state := k.agent(t, k.saved, []string{weather(ask), clock(auto)})
	for operation, apply := range map[string]func(){
		"create": func() { a.create(k.plan(t, k.absent(), config)) },
		"update": func() { a.update(state, k.plan(t, state, config)) },
	} {
		apply()
		for at, want := range map[string]string{
			"tools.0.name": "get_weather", "tools.0.permission_policy": `{"type":"always_allow"}`,
			"tools.1.name": "get_time", "tools.1.permission_policy": `{"type":"auto"}`,
			"tools.2.name": "get_forecast", "tools.2.permission_policy": `{"type":"always_ask"}`,
		} {
			if got := gjson.Get(a.sent, at).String(); got != want {
				t.Errorf("the %s sent %s: got %s, want %s in %s", operation, at, got, want, a.sent)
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

func TestOtherKindsOfToolAreSavedAsReturned(t *testing.T) {
	t.Parallel()
	k := betaAgent
	a := k.returning(t,
		`{"type":"agent_toolset_20260401","configs":[{"type":"bash","enabled":true}],"default_config":{"enabled":true,"permission_policy":{"type":"auto"}}}`)
	for operation, state := range map[string]tftypes.Value{
		"create": a.create(k.plan(t, k.absent(), k.agent(t, k.written, []string{`{"agent_toolset_20260401":{}}`}))),
		"import": a.imported(k.absent()),
	} {
		expect(t, operation+" saved", state, map[string]string{
			"tools.0.agent_toolset_20260401.configs.0.bash.permission_policy": "null",
			"tools.0.agent_toolset_20260401.default_config.permission_policy": auto,
		})
	}
}

// On Amazon Bedrock the service fills in a policy that the configuration leaves
// out, so the plan names none.
func TestABedrockAgentIsPlannedNoDefault(t *testing.T) {
	t.Parallel()
	k := betaBedrockAgent
	unfilled := map[string]string{policy0: knownAfterApply, policy1: auto}
	expect(t, "a create planned", k.plan(t, k.absent(), k.agent(t, k.written, []string{weather(""), clock(auto)})), unfilled)
	state := k.agent(t, k.saved, []string{weather(ask), clock(ask)})
	expect(t, "an update planned", k.plan(t, state, k.agent(t, k.written, []string{edited(""), clock(auto)})), unfilled)
}

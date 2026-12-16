// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

// A workspace works without inference_data_privacy, so a request has that
// argument's value of `anthropic-beta` only if `betas` lists it, on the resource or
// data source or on the provider block. All the listed values share one header
// line: a login keeps only the first line.
func TestABetaWorkspaceSendsOnlyTheBetasListed(t *testing.T) {
	const (
		privacy   = "efs-2026-10-01"
		oneType   = "anthropic_beta_workspace"
		listType  = "anthropic_beta_workspaces"
		workspace = `{"id":"wrkspc_1","type":"workspace","name":"one","display_color":"#6C5BB9","tags":{},"external_key_id":null,"user_profile_id":null,
			"compartment_id":"c","created_at":"2026-11-01T00:00:00Z","archived_at":null,
			"data_residency":{"workspace_geo":"us","default_inference_geo":"global","allowed_inference_geos":"unrestricted"},
			"inference_data_privacy":{"human_review":{"type":"enabled"},"safeguards_storage":{"type":"internal"},"transcripts_storage":{"type":"internal"}}}`
	)
	text := func(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }
	// list is null with no values, as an argument that the configuration leaves out is.
	list := func(values ...string) tftypes.Value {
		if len(values) == 0 {
			return tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)
		}
		var elements []tftypes.Value
		for _, v := range values {
			elements = append(elements, text(v))
		}
		return tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, elements)
	}

	for credential, block := range map[string]func(t *testing.T, dir, api string) map[string]tftypes.Value{
		"an API key": func(_ *testing.T, _, api string) map[string]tftypes.Value {
			return map[string]tftypes.Value{"api_key": text("sk-ant-test"), "base_url": text(api)}
		},
		"a token": func(_ *testing.T, _, api string) map[string]tftypes.Value {
			return map[string]tftypes.Value{"auth_token": text("token"), "base_url": text(api)}
		},
		"a login": func(t *testing.T, dir, api string) map[string]tftypes.Value {
			writeProfile(t, dir, "work", "tok-work", api)
			return map[string]tftypes.Value{"profile": text("work")}
		},
	} {
		for listed, lists := range map[string]struct{ betas, onProvider []string }{
			"no betas":                     {},
			"other values":                 {[]string{"mine"}, []string{"all"}},
			"the value":                    {[]string{"mine", privacy}, []string{"all"}},
			"the value on the provider":    {nil, []string{privacy}},
			"other values on the provider": {nil, []string{"all"}},
		} {
			t.Run(credential+", "+listed, func(t *testing.T) {
				betas := lists.betas
				ctx := context.Background()
				dir := isolateEnv(t)
				var mu sync.Mutex
				sent := map[string][]string{}
				api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("content-type", "application/json")
					w.Header().Set("anthropic-organization-id", testOrg)
					if !strings.HasPrefix(r.URL.Path, "/v1/organizations/workspaces") {
						_, _ = w.Write([]byte(`{"data":[],"has_more":false}`))
						return
					}
					mu.Lock()
					sent[r.Method+" "+r.URL.Path] = r.Header.Values("anthropic-beta")
					mu.Unlock()
					if r.Method == http.MethodGet && r.URL.Path == "/v1/organizations/workspaces" {
						_, _ = w.Write([]byte(`{"data":[` + workspace + `],"has_more":false,"first_id":"wrkspc_1","last_id":"wrkspc_1"}`))
						return
					}
					_, _ = w.Write([]byte(workspace))
				}))
				t.Cleanup(api.Close)
				// took checks the one request made since the last call, whose resource or data source lists betas.
				took := func(request string, betas []string) {
					t.Helper()
					mu.Lock()
					defer mu.Unlock()
					lines, made := sent[request]
					if !made || len(sent) != 1 {
						t.Fatalf("requests = %v, want %s alone", sent, request)
					}
					clear(sent)
					if len(lines) > 1 {
						t.Fatalf("%s: anthropic-beta has %d lines: %q", request, len(lines), lines)
					}
					var values []string
					if len(lines) == 1 {
						values = strings.Split(lines[0], ",")
					}
					want := slices.Concat(betas, lists.onProvider)
					// A login adds a value of its own at the end.
					if len(values) < len(want) || !slices.Equal(values[:len(want)], want) || slices.Contains(values[len(want):], privacy) {
						t.Errorf("%s: anthropic-beta = %q, want it to start with %q and have %s nowhere else", request, values, want, privacy)
					}
				}
				failOn := func(what string, err error, diags []*tfprotov6.Diagnostic) {
					t.Helper()
					if err != nil || len(protoErrors(diags)) != 0 {
						t.Fatalf("%s: %v %v", what, err, protoErrors(diags))
					}
				}

				settings := block(t, dir, api.URL)
				settings["organization_id"], settings["betas"] = text(testOrg), list(lists.onProvider...)
				srv := providerserver.NewProtocol6(internal.NewProvider("test")())()
				configured, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: with(t, internal.ProviderSchema(ctx).Type().TerraformType(ctx), nil, settings)})
				failOn("configure", err, configured.Diagnostics)

				typ := resourceType(t, srv, oneType)
				apply := func(what string, prior, config *tfprotov6.DynamicValue, private []byte) *tfprotov6.ApplyResourceChangeResponse {
					t.Helper()
					planned, err := srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: oneType, PriorState: prior, ProposedNewState: config, Config: config, PriorPrivate: private})
					failOn("plan to "+what, err, planned.Diagnostics)
					applied, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: oneType, PriorState: prior, PlannedState: planned.PlannedState, Config: config, PlannedPrivate: planned.PlannedPrivate})
					failOn(what, err, applied.Diagnostics)
					return applied
				}
				config := with(t, typ, nil, map[string]tftypes.Value{"name": text("one"), "betas": list(betas...), "deletion_protection": tftypes.NewValue(tftypes.Bool, false)})
				created := apply("create", null(t, typ), config, nil)
				took("POST /v1/organizations/workspaces", betas)

				read, err := srv.ReadResource(ctx, &tfprotov6.ReadResourceRequest{TypeName: oneType, CurrentState: created.NewState, Private: created.Private})
				failOn("read", err, read.Diagnostics)
				took("GET /v1/organizations/workspaces/wrkspc_1", betas)

				config = with(t, typ, config, map[string]tftypes.Value{"display_color": text("#D97757")})
				coloured := apply("update", read.NewState, config, read.Private)
				took("POST /v1/organizations/workspaces/wrkspc_1", betas)

				// A change to betas alone writes nothing, and tries the new list on a read.
				more := append(slices.Clone(betas), "more")
				relisted := apply("change betas", coloured.NewState, with(t, typ, config, map[string]tftypes.Value{"betas": list(more...)}), coloured.Private)
				took("GET /v1/organizations/workspaces/wrkspc_1", more)

				imported, err := srv.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{TypeName: oneType, ID: "wrkspc_1"})
				failOn("import", err, imported.Diagnostics)
				// An import has no configuration, so it sends none of the resource's own betas.
				took("GET /v1/organizations/workspaces/wrkspc_1", nil)

				apply("destroy", relisted.NewState, null(t, typ), relisted.Private)
				took("POST /v1/organizations/workspaces/wrkspc_1/archive", more)

				schemas, err := srv.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
				failOn("schema", err, schemas.Diagnostics)
				one, err := srv.ReadDataSource(ctx, &tfprotov6.ReadDataSourceRequest{TypeName: oneType, Config: with(t, schemas.DataSourceSchemas[oneType].ValueType(), nil, map[string]tftypes.Value{"workspace_id": text("wrkspc_1"), "betas": list(betas...)})})
				failOn("read the data source", err, one.Diagnostics)
				took("GET /v1/organizations/workspaces/wrkspc_1", betas)
				all, err := srv.ReadDataSource(ctx, &tfprotov6.ReadDataSourceRequest{TypeName: listType, Config: with(t, schemas.DataSourceSchemas[listType].ValueType(), nil, map[string]tftypes.Value{"betas": list(betas...)})})
				failOn("read the list", err, all.Diagnostics)
				took("GET /v1/organizations/workspaces", betas)
			})
		}
	}
}

// privacyAPI has one workspace. It returns inference_data_privacy only with its
// value of `anthropic-beta`, counts the reads, and keeps the body of each update.
type privacyAPI struct {
	t      *testing.T
	url    string
	reads  atomic.Int32
	mu     sync.Mutex
	writes []string
}

const betaWorkspaceType = "anthropic_beta_workspace"

func newPrivacyAPI(t *testing.T) *privacyAPI {
	const (
		fields = `"id":"wrkspc_1","type":"workspace","name":"one","display_color":"#6C5BB9","tags":{},"external_key_id":null,"user_profile_id":null,
			"compartment_id":"c","created_at":"2026-11-01T00:00:00Z","archived_at":null,
			"data_residency":{"workspace_geo":"us","default_inference_geo":"global","allowed_inference_geos":"unrestricted"}`
		privacy = `,"inference_data_privacy":{"human_review":{"type":"enabled"},"safeguards_storage":{"type":"external","external_storage_id":"estrg_1"},"transcripts_storage":{"type":"internal"}}`
	)
	isolateEnv(t)
	a := &privacyAPI{t: t}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.Header().Set("anthropic-organization-id", testOrg)
		if !strings.HasPrefix(r.URL.Path, "/v1/organizations/workspaces") {
			_, _ = w.Write([]byte(`{"data":[],"has_more":false}`))
			return
		}
		if r.Method == http.MethodGet {
			a.reads.Add(1)
		} else {
			body, _ := io.ReadAll(r.Body)
			a.mu.Lock()
			a.writes = append(a.writes, string(body))
			a.mu.Unlock()
		}
		if strings.Contains(r.Header.Get("anthropic-beta"), "efs-2026-10-01") {
			_, _ = w.Write([]byte(`{` + fields + privacy + `}`))
			return
		}
		_, _ = w.Write([]byte(`{` + fields + `}`))
	}))
	t.Cleanup(api.Close)
	a.url = api.URL
	return a
}

// sent is the body of each update so far.
func (a *privacyAPI) sent() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.writes)
}

func (a *privacyAPI) failOn(what string, err error, diags []*tfprotov6.Diagnostic) {
	a.t.Helper()
	if err != nil || len(protoErrors(diags)) != 0 {
		a.t.Fatalf("%s: %v %v", what, err, protoErrors(diags))
	}
}

// provider is a provider whose block lists betas.
func (a *privacyAPI) provider(betas tftypes.Value) tfprotov6.ProviderServer {
	a.t.Helper()
	ctx := context.Background()
	srv := providerserver.NewProtocol6(internal.NewProvider("test")())()
	configured, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: with(a.t, internal.ProviderSchema(ctx).Type().TerraformType(ctx), nil, map[string]tftypes.Value{
		"organization_id": tftypes.NewValue(tftypes.String, testOrg), "api_key": tftypes.NewValue(tftypes.String, "sk-ant-test"), "base_url": tftypes.NewValue(tftypes.String, a.url), "betas": betas,
	})})
	a.failOn("configure", err, configured.Diagnostics)
	return srv
}

// imported is the workspace's state after an import, which holds no inference_data_privacy.
func (a *privacyAPI) imported(srv tfprotov6.ProviderServer) *tfprotov6.DynamicValue {
	a.t.Helper()
	imported, err := srv.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{TypeName: betaWorkspaceType, ID: "wrkspc_1"})
	a.failOn("import", err, imported.Diagnostics)
	state := imported.ImportedResources[0].State
	if held := attributes(a.t, resourceType(a.t, srv, betaWorkspaceType), state)["inference_data_privacy"]; !held.IsNull() {
		a.t.Fatalf("state starts with inference_data_privacy = %s", held)
	}
	return state
}

// update plans and applies a configuration that sets `name` and changes, as
// `-refresh=false` does. It returns inference_data_privacy as planned and as
// applied, with the new state. Terraform fails an apply that returns another
// value than the plan promised, and so does this.
func (a *privacyAPI) update(srv tfprotov6.ProviderServer, prior *tfprotov6.DynamicValue, changes map[string]tftypes.Value) (plan, got tftypes.Value, state *tfprotov6.DynamicValue) {
	a.t.Helper()
	ctx := context.Background()
	typ := resourceType(a.t, srv, betaWorkspaceType)
	config := with(a.t, typ, with(a.t, typ, nil, map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, "one")}), changes)
	planned, err := srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: betaWorkspaceType, PriorState: prior, ProposedNewState: with(a.t, typ, prior, changes), Config: config})
	a.failOn("plan", err, planned.Diagnostics)
	applied, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: betaWorkspaceType, PriorState: prior, PlannedState: planned.PlannedState, Config: config, PlannedPrivate: planned.PlannedPrivate})
	a.failOn("apply", err, applied.Diagnostics)
	plan, got = attributes(a.t, typ, planned.PlannedState)["inference_data_privacy"], attributes(a.t, typ, applied.NewState)["inference_data_privacy"]
	if plan.IsFullyKnown() && !plan.Equal(got) {
		a.t.Errorf("inference_data_privacy was planned as %s and is %s", plan, got)
	}
	return plan, got, applied.NewState
}

// betasList is null with no values, as an argument that the configuration leaves out is.
func betasList(values ...string) tftypes.Value {
	if len(values) == 0 {
		return tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, nil)
	}
	var elements []tftypes.Value
	for _, v := range values {
		elements = append(elements, tftypes.NewValue(tftypes.String, v))
	}
	return tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, elements)
}

// The API returns inference_data_privacy only with its value of `anthropic-beta`.
// State from before `betas` listed the value holds none, so the update that adds
// the value is the first to read it, and the plan must leave room for that. Any
// other update still plans no value. A change to `betas` alone writes nothing.
func TestAnUpdateThatChangesBetasCanReadInferenceDataPrivacy(t *testing.T) {
	for name, tc := range map[string]struct {
		betas tftypes.Value
		reads bool
	}{
		"to the value":     {betasList("efs-2026-10-01"), true},
		"to another value": {betasList("mine"), false},
		"not at all":       {betasList(), false},
	} {
		for also, changes := range map[string]map[string]tftypes.Value{
			"alone":               {},
			"with another change": {"display_color": tftypes.NewValue(tftypes.String, "#D97757")},
		} {
			// Terraform applies no plan that changes nothing.
			if tc.betas.IsNull() && len(changes) == 0 {
				continue
			}
			t.Run(name+", "+also, func(t *testing.T) {
				api := newPrivacyAPI(t)
				srv := api.provider(betasList())
				writes := len(changes)
				changes["betas"] = tc.betas
				plan, got, _ := api.update(srv, api.imported(srv), changes)
				if plan.IsKnown() != tc.betas.IsNull() {
					t.Errorf("inference_data_privacy is planned as %s", plan)
				}
				if got.IsNull() == tc.reads {
					t.Errorf("inference_data_privacy = %s", got)
				}
				if sent := api.sent(); len(sent) != writes {
					t.Errorf("updates sent: %q, want %d", sent, writes)
				}
			})
		}
	}
}

// With inference_data_privacy in state, an update that writes needs no read, and
// so no read can fail it.
func TestAnUpdateThatWritesReadsNothingWithInferenceDataPrivacyInState(t *testing.T) {
	api := newPrivacyAPI(t)
	srv := api.provider(betasList())
	_, _, state := api.update(srv, api.imported(srv), map[string]tftypes.Value{"betas": betasList("efs-2026-10-01")})
	before := api.reads.Load()
	api.update(srv, state, map[string]tftypes.Value{"betas": betasList("efs-2026-10-01", "mine"), "name": tftypes.NewValue(tftypes.String, "two")})
	if reads, sent := api.reads.Load()-before, api.sent(); reads != 0 || len(sent) != 1 {
		t.Errorf("reads: %d, updates sent: %q", reads, sent)
	}
}

// An import can't see the resource's `betas`, so its state holds no
// inference_data_privacy and the first plan shows the members set as new. The
// apply sends only those that differ from what the workspace has: an Admin API
// key may not set any.
func TestTheFirstApplyAfterAnImportSendsOnlyThePrivacyThatDiffers(t *testing.T) {
	for storage, want := range map[string][]string{
		"estrg_1": nil,
		"estrg_2": {`{"inference_data_privacy":{"safeguards_storage":{"external_storage_id":"estrg_2","type":"external"}}}`},
	} {
		t.Run(storage, func(t *testing.T) {
			api := newPrivacyAPI(t)
			srv := api.provider(betasList())
			privacy := resourceType(t, srv, betaWorkspaceType).(tftypes.Object).AttributeTypes["inference_data_privacy"].(tftypes.Object)
			safeguards := privacy.AttributeTypes["safeguards_storage"].(tftypes.Object)
			_, got, _ := api.update(srv, api.imported(srv), map[string]tftypes.Value{
				"betas": betasList("efs-2026-10-01"),
				"inference_data_privacy": tftypes.NewValue(privacy, map[string]tftypes.Value{
					"human_review":        tftypes.NewValue(privacy.AttributeTypes["human_review"], nil),
					"transcripts_storage": tftypes.NewValue(privacy.AttributeTypes["transcripts_storage"], nil),
					"safeguards_storage": tftypes.NewValue(safeguards, map[string]tftypes.Value{
						"internal": tftypes.NewValue(safeguards.AttributeTypes["internal"], nil),
						"none":     tftypes.NewValue(safeguards.AttributeTypes["none"], nil),
						"external": tftypes.NewValue(safeguards.AttributeTypes["external"], map[string]tftypes.Value{"external_storage_id": tftypes.NewValue(tftypes.String, storage)}),
					}),
				}),
			})
			if sent := api.sent(); !slices.Equal(sent, want) {
				t.Errorf("updates sent: %q, want %q", sent, want)
			}
			var members map[string]tftypes.Value
			if err := got.As(&members); err != nil || members["human_review"].IsNull() || members["transcripts_storage"].IsNull() {
				t.Errorf("inference_data_privacy = %s", got)
			}
		})
	}
}

// A plan made without a refresh can hold no inference_data_privacy though the
// update's response has one. The apply keeps what was planned, and the next
// refresh reads the value.
func TestAnUpdateKeepsThePlannedAbsenceOfInferenceDataPrivacy(t *testing.T) {
	for name, listed := range map[string]struct{ onProvider, inState tftypes.Value }{
		"the value newly on the provider block": {betasList("efs-2026-10-01"), betasList()},
		"the value in state":                    {betasList(), betasList("efs-2026-10-01")},
	} {
		t.Run(name, func(t *testing.T) {
			api := newPrivacyAPI(t)
			srv := api.provider(betasList())
			typ := resourceType(t, srv, betaWorkspaceType)
			prior := with(t, typ, api.imported(srv), map[string]tftypes.Value{"betas": listed.inState})

			srv = api.provider(listed.onProvider)
			plan, _, state := api.update(srv, prior, map[string]tftypes.Value{"betas": listed.inState, "display_color": tftypes.NewValue(tftypes.String, "#D97757")})
			if sent := api.sent(); !plan.IsNull() || len(sent) != 1 {
				t.Fatalf("inference_data_privacy is planned as %s, updates sent: %q", plan, sent)
			}
			read, err := srv.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{TypeName: betaWorkspaceType, CurrentState: state})
			api.failOn("read", err, read.Diagnostics)
			if got := attributes(t, typ, read.NewState)["inference_data_privacy"]; got.IsNull() {
				t.Errorf("after a refresh, inference_data_privacy = %s", got)
			}
		})
	}
}

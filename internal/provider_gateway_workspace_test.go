// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

// cloudGateways are a provider block for each gateway, and where that gateway
// has the organization's routes. On Google Cloud they are outside the block's
// workspace.
var cloudGateways = map[string]struct {
	block        map[string]string
	organization string
}{
	"aws": {
		map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked", "api_key": "gateway-key"},
		"/v1/organizations/",
	},
	"google_cloud": {
		map[string]string{"platform": "google_cloud", "google_cloud_project": "proj", "auth_token": "google-token"},
		"/v1/projects/proj/locations/global/claudeOrganization/invoke/v1/organizations/",
	},
}

// gatewayRun is the provider on a gateway, and the requests a stand-in for the
// gateway has had since the last step.
type gatewayRun struct {
	tfprotov6.ProviderServer
	t    *testing.T
	mu   sync.Mutex
	sent []string
}

// onGateway configures the provider with a gateway's block. The stand-in
// answers each request with what reply returns.
func onGateway(t *testing.T, block map[string]string, reply func(*http.Request) any) *gatewayRun {
	t.Helper()
	ctx := context.Background()
	isolateEnv(t)
	run := &gatewayRun{t: t}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		run.mu.Lock()
		defer run.mu.Unlock()
		w.Header().Set("content-type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/v1/models") {
			_, _ = w.Write([]byte(`{"data":[],"has_more":false}`))
			return
		}
		run.sent = append(run.sent, r.Method+" "+r.URL.Path)
		_ = json.NewEncoder(w).Encode(reply(r))
	}))
	t.Cleanup(api.Close)
	routeGatewayTo(t, api.URL)

	run.ProviderServer = providerserver.NewProtocol6(internal.NewProviderWithGatewayTransport("test", stubRoutes))()
	settings := map[string]tftypes.Value{"workspace_id": tftypes.NewValue(tftypes.String, testWorkspace)}
	for name, v := range block {
		settings[name] = tftypes.NewValue(tftypes.String, v)
	}
	configured, err := run.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: with(t, internal.ProviderSchema(ctx).Type().TerraformType(ctx), nil, settings)})
	run.took("configure", err, configured.Diagnostics)
	return run
}

// took fails the test unless a step worked and sent exactly these requests.
func (run *gatewayRun) took(doing string, err error, diags []*tfprotov6.Diagnostic, want ...string) {
	run.t.Helper()
	if err != nil || len(protoErrors(diags)) != 0 {
		run.t.Fatalf("%s: %v %v", doing, err, protoErrors(diags))
	}
	run.mu.Lock()
	defer run.mu.Unlock()
	if !slices.Equal(run.sent, want) {
		run.t.Errorf("%s sent %q, want %q", doing, run.sent, want)
	}
	run.sent = nil
}

// apply plans a change, which sends nothing, and applies it.
func (run *gatewayRun) apply(typeName, doing string, prior, proposed, config *tfprotov6.DynamicValue, private []byte, want string) *tfprotov6.ApplyResourceChangeResponse {
	run.t.Helper()
	ctx := context.Background()
	planned, err := run.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: typeName, PriorState: prior, ProposedNewState: proposed, Config: config, PriorPrivate: private})
	run.took("plan to "+doing, err, planned.Diagnostics)
	applied, err := run.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: typeName, PriorState: prior, PlannedState: planned.PlannedState, Config: config, PlannedPrivate: planned.PlannedPrivate})
	run.took(doing, err, applied.Diagnostics, want)
	return applied
}

func TestEachGatewayManagesWorkspaces(t *testing.T) {
	for name, gateway := range cloudGateways {
		for _, typeName := range []string{"anthropic_workspace", "anthropic_beta_workspace"} {
			t.Run(name+", "+typeName, func(t *testing.T) {
				ctx := context.Background()
				routes := gateway.organization + "workspaces"
				one := routes + "/wrkspc_1"
				workspace := map[string]any{
					"id": "wrkspc_1", "type": "workspace", "display_color": "#6C5BB9", "tags": map[string]string{},
					"compartment_id": "c", "created_at": "2026-11-01T00:00:00Z", "archived_at": nil,
					"data_residency": map[string]string{"workspace_geo": "us", "default_inference_geo": "global", "allowed_inference_geos": "unrestricted"},
				}
				run := onGateway(t, gateway.block, func(r *http.Request) any {
					var body struct{ Name string }
					if _ = json.NewDecoder(r.Body).Decode(&body); body.Name != "" {
						workspace["name"] = body.Name
					}
					if r.Method == http.MethodGet && r.URL.Path == routes {
						return map[string]any{"data": []any{workspace}, "has_more": false}
					}
					return workspace
				})

				typ := resourceType(t, run, typeName)
				named := func(state *tfprotov6.DynamicValue, name string) *tfprotov6.DynamicValue {
					return with(t, typ, state, map[string]tftypes.Value{"name": tftypes.NewValue(tftypes.String, name), "deletion_protection": tftypes.NewValue(tftypes.Bool, false)})
				}

				created := run.apply(typeName, "create", null(t, typ), named(nil, "one"), named(nil, "one"), nil, "POST "+routes)
				read, err := run.ReadResource(ctx, &tfprotov6.ReadResourceRequest{TypeName: typeName, CurrentState: created.NewState, Private: created.Private})
				run.took("read", err, read.Diagnostics, "GET "+one)
				updated := run.apply(typeName, "update", read.NewState, named(read.NewState, "two"), named(nil, "two"), read.Private, "POST "+one)

				imported, err := run.ImportResourceState(ctx, &tfprotov6.ImportResourceStateRequest{TypeName: typeName, ID: "wrkspc_1"})
				run.took("import", err, imported.Diagnostics, "GET "+one)
				readTimes(t, run, typeName, map[string]string{"workspace_id": "wrkspc_1"})
				run.took("the data source", nil, nil, "GET "+one)
				readTimes(t, run, typeName+"s", nil)
				run.took("the list data source", nil, nil, "GET "+routes)

				run.apply(typeName, "destroy", updated.NewState, null(t, typ), null(t, typ), updated.Private, "POST "+one+"/archive")
			})
		}
	}
}

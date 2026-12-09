// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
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

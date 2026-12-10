// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
)

const (
	// workspaceC exists, but the user of "key-any" is not a member of it.
	workspaceC = "wrkspc_01c"

	anyKeyNamed = "a personal or service account key that isn't scoped to a workspace, acting in workspace "
)

// newSelectingAPI is the API as it treats the anthropic-workspace-id request
// header. It holds vlt_1 in workspaceA, and a vault answers 404 from any other
// workspace. take returns each request with the workspace it named, if any.
//
//   - "key-a" is workspaceA's key. Naming workspaceA changes nothing, and naming
//     another workspace is a 404.
//   - "key-any" isn't scoped to a workspace. It acts in the workspace a request
//     names, which must be workspaceA or workspaceB, and on the Admin API.
//   - "sk-ant-admin01-test" is an Admin API key and "tok-work" a login in
//     testWorkspace. Whatever they name is ignored.
//
// Neither of the first two may name a workspace to the Admin API.
func newSelectingAPI(t *testing.T) *workspaceAPI {
	t.Helper()
	f := &workspaceAPI{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		named := r.Header.Get("anthropic-workspace-id")
		f.mu.Lock()
		f.paths = append(f.paths, strings.TrimSpace(r.Method+" "+r.URL.Path+" "+named))
		f.mu.Unlock()
		w.Header().Set("content-type", "application/json")
		w.Header().Set("anthropic-organization-id", testOrg)
		fail := func(status int, kind, message string) {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"` + kind + `","message":"` + message + `"}}`))
		}
		credential := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		workspace := map[string]string{"key-a": workspaceA, "tok-work": testWorkspace}[credential]
		if !strings.HasPrefix(credential, "key-") {
			named = ""
		}

		if strings.HasPrefix(r.URL.Path, "/v1/organizations/") {
			switch {
			case named != "":
				fail(http.StatusBadRequest, "invalid_request_error", "anthropic-workspace-id is not supported on Admin API endpoints; remove the header.")
			case r.URL.Path == "/v1/organizations/me":
				_, _ = w.Write([]byte(`{"id":"` + testOrg + `","type":"organization"}`))
			case workspace != "":
				fail(http.StatusUnauthorized, "authentication_error", "The Admin API requires an Admin API key or an organization-scoped API key.")
			case r.URL.Path == "/v1/organizations/workspaces":
				_, _ = w.Write([]byte(`{"id":"wrkspc_01new","type":"workspace","name":"one","created_at":"2026-01-01T00:00:00Z","archived_at":null,"display_color":"#6C5BB9"}`))
			default:
				fail(http.StatusNotFound, "not_found_error", "not found")
			}
			return
		}

		switch {
		case credential == "sk-ant-admin01-test":
			fail(http.StatusUnauthorized, "authentication_error", "Authentication failed")
			return
		case credential == "key-any" && named == "":
			fail(http.StatusBadRequest, "invalid_request_error", "This API key is not scoped to a workspace, so this request must include the anthropic-workspace-id header with the ID of the workspace to use. Add the header, or use an API key that is scoped to a workspace.")
			return
		case credential == "key-any" && (named == workspaceA || named == workspaceB):
			workspace = named
		case named != "" && named != workspace:
			fail(http.StatusNotFound, "not_found_error", "Workspace `0198c0de-0000-7000-8000-000000000000` not found.")
			return
		}
		w.Header().Set("anthropic-workspace-id", workspace)
		switch {
		case r.URL.Path == "/v1/models":
			_, _ = w.Write([]byte(`{"data":[],"has_more":false}`))
		case r.URL.Path == "/v1/vaults" || r.URL.Path == "/v1/vaults/vlt_1" && workspace == workspaceA:
			_, _ = w.Write([]byte(`{"id":"vlt_1","type":"vault","display_name":"one","metadata":{},"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z","archived_at":null}`))
		default:
			fail(http.StatusNotFound, "not_found_error", "not found")
		}
	}))
	t.Cleanup(f.Close)
	return f
}

// createResource plans and applies a new resource with one attribute set.
func createResource(t *testing.T, srv tfprotov6.ProviderServer, typeName, attribute, value string) *tfprotov6.ApplyResourceChangeResponse {
	t.Helper()
	ctx := context.Background()
	typ := resourceType(t, srv, typeName)
	config := with(t, typ, nil, map[string]tftypes.Value{attribute: tftypes.NewValue(tftypes.String, value)})
	planned, err := srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: typeName, PriorState: null(t, typ), ProposedNewState: config, Config: config})
	if err != nil || len(protoErrors(planned.Diagnostics)) != 0 {
		t.Fatalf("plan: %v %v", err, protoErrors(planned.Diagnostics))
	}
	created, err := srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: typeName, PriorState: null(t, typ), PlannedState: planned.PlannedState, Config: config, PlannedPrivate: planned.PlannedPrivate})
	if err != nil || len(protoErrors(created.Diagnostics)) != 0 {
		t.Fatalf("apply: %v %v", err, protoErrors(created.Diagnostics))
	}
	return created
}

func wantRequests(t *testing.T, api *workspaceAPI, what string, want ...string) {
	t.Helper()
	if got := api.take(); !slices.Equal(got, want) {
		t.Errorf("%s sent %q, want %q", what, got, want)
	}
}

// One key manages a workspace's resources and the organization's in one run.
func TestAKeyNotScopedToAWorkspaceActsInTheBlocksWorkspace(t *testing.T) {
	isolateEnv(t)
	api := newSelectingAPI(t)

	srv := api.block(t, "key-any", workspaceA)
	wantRequests(t, api, "the start", "GET /v1/models", "GET /v1/organizations/me", "GET /v1/models "+workspaceA)

	vault := createResource(t, srv, vaultType, "display_name", "one")
	wantRequests(t, api, "the vault's create", "POST /v1/vaults "+workspaceA)
	if errs := protoErrors(readVault(t, srv, vault.NewState, vault.Private).Diagnostics); len(errs) != 0 {
		t.Fatalf("read: %v", errs)
	}
	wantRequests(t, api, "the vault's read", "GET /v1/vaults/vlt_1 "+workspaceA)

	createResource(t, srv, "anthropic_workspace", "name", "one")
	wantRequests(t, api, "the workspace's create", "POST /v1/organizations/workspaces")

	// The vault's workspace is on record, so a block that names another one can't
	// read it as missing and drop it from state.
	elsewhere := api.block(t, "key-any", workspaceB)
	api.take()
	read := readVault(t, elsewhere, vault.NewState, vault.Private)
	if errs := protoErrors(read.Diagnostics); !slices.Equal(errs, []string{"Resource belongs to another workspace"}) {
		t.Fatalf("errors = %v", errs)
	}
	if want := "This anthropic_beta_vault belongs to workspace " + workspaceA + ", but this block uses workspace " + workspaceB + ". Point the block at " + workspaceA + ", or run `terraform state rm`, then create or import it in " + workspaceB + "."; read.Diagnostics[0].Detail != want {
		t.Errorf("detail = %q, want %q", read.Diagnostics[0].Detail, want)
	}
	wantRequests(t, api, "the refused read")
}

func TestConfigureTellsTheGuardsTheBlocksWorkspace(t *testing.T) {
	isolateEnv(t)
	api := newSelectingAPI(t)
	resp, logged := configureLogged(t, map[string]string{"organization_id": testOrg, "api_key": "key-any", "base_url": api.URL, "workspace_id": workspaceB})
	if errs := errorSummaries(resp); len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	got := *resp.ResourceData.(*platform.ProviderData)
	got.Client = nil
	if want := (platform.ProviderData{Platform: platform.FirstParty, OrganizationID: testOrg, WorkspaceID: workspaceB, Credential: anyKeyNamed + workspaceB, OrganizationScoped: true, NoWorkspaceKey: true, WorkspaceFromBlock: true}); got != want {
		t.Errorf("ProviderData = %+v, want %+v", got, want)
	}
	want := "This run reads and changes resources in workspace " + workspaceB + " of organization " + testOrg + ", and organization-level resources."
	if !slices.Equal(logged, []string{want}) {
		t.Errorf("logged = %q, want %q", logged, want)
	}
}

// Every vault would otherwise read as missing and fall out of state.
func TestAKeyNotScopedToAWorkspaceIsStoppedAtAWorkspaceItCannotUse(t *testing.T) {
	isolateEnv(t)
	api := newSelectingAPI(t)
	resp := configure(t, map[string]string{"organization_id": testOrg, "api_key": "key-any", "base_url": api.URL, "workspace_id": workspaceC})
	errs := resp.Diagnostics.Errors()
	if len(errs) != 1 || errs[0].Summary() != "Workspace check failed" || resp.ResourceData != nil {
		t.Fatalf("want the workspace check alone to fail, got %v", errorSummaries(resp))
	}
	detail := strings.Join(strings.Fields(errs[0].Detail()), " ")
	if want := "the configured API key can't use workspace_id = " + workspaceC; detail != want {
		t.Errorf("detail = %q, want %q", detail, want)
	}
	wantRequests(t, api, "the start", "GET /v1/models", "GET /v1/organizations/me", "GET /v1/models "+workspaceC)
}

// For a credential that is for one workspace, workspace_id is only a check: its
// requests are the ones it sends without workspace_id.
func TestWorkspaceIDChangesNoRequestOfAWorkspaceKey(t *testing.T) {
	isolateEnv(t)
	api := newSelectingAPI(t)

	srv := api.block(t, "key-a", workspaceA)
	vault := createResource(t, srv, vaultType, "display_name", "one")
	if errs := protoErrors(readVault(t, srv, vault.NewState, vault.Private).Diagnostics); len(errs) != 0 {
		t.Fatalf("read: %v", errs)
	}
	wantRequests(t, api, "a workspace key", "GET /v1/models", "POST /v1/vaults", "GET /v1/vaults/vlt_1")

	resp := configure(t, map[string]string{"organization_id": testOrg, "api_key": "key-a", "base_url": api.URL, "workspace_id": workspaceB})
	want := "Workspace check failed: the configured credentials act in workspace " + workspaceA + ", but the provider is pinned to workspace_id = " + workspaceB + "; refusing to plan or apply. Use credentials for that workspace or update workspace_id"
	if errs := errorSummaries(resp); !slices.Equal(errs, []string{want}) {
		t.Errorf("errors = %q, want %q", errs, want)
	}
	wantRequests(t, api, "a mismatched start", "GET /v1/models")

	resp = configure(t, map[string]string{"organization_id": testOrg, "api_key": "sk-ant-admin01-test", "base_url": api.URL, "workspace_id": workspaceA})
	want = "Workspace check failed: the configured credentials are an Admin API key, an organization-level credential, which cannot be combined with workspace_id = " + workspaceA + ". Remove workspace_id, or use credentials for that workspace"
	if errs := errorSummaries(resp); !slices.Equal(errs, []string{want}) {
		t.Errorf("errors = %q, want %q", errs, want)
	}
	wantRequests(t, api, "an Admin API key's start", "GET /v1/organizations/me")
}

// A profile that records a workspace names it on every request by itself, the
// Admin API's included.
func TestWorkspaceIDChangesNoRequestOfAProfile(t *testing.T) {
	dir := isolateEnv(t)
	api := newSelectingAPI(t)
	writeProfile(t, dir, "work", "tok-work", api.URL)
	for _, attrs := range []map[string]string{
		{"organization_id": testOrg, "profile": "work"},
		{"organization_id": testOrg, "profile": "work", "workspace_id": testWorkspace},
	} {
		resp := configure(t, attrs)
		if errs := errorSummaries(resp); len(errs) != 0 {
			t.Fatalf("%v: %v", attrs, errs)
		}
		for _, path := range []string{"v1/vaults", "v1/organizations/me"} {
			var ignored any
			if err := resp.ResourceData.(*platform.ProviderData).Client.Get(context.Background(), path, nil, &ignored); err != nil {
				t.Fatal(err)
			}
		}
		wantRequests(t, api, fmt.Sprint(attrs), "GET /v1/models "+testWorkspace, "GET /v1/vaults "+testWorkspace, "GET /v1/organizations/me "+testWorkspace)
	}
}

func TestNoWorkspaceIsNamedWithoutWorkspaceID(t *testing.T) {
	isolateEnv(t)
	api := newSelectingAPI(t)

	srv := api.block(t, "key-a", "")
	createResource(t, srv, vaultType, "display_name", "one")
	wantRequests(t, api, "a workspace key", "GET /v1/models", "POST /v1/vaults")

	// The API's refusal says to add a header, which only workspace_id does.
	srv = api.block(t, "key-any", "")
	createResource(t, srv, "anthropic_workspace", "name", "one")
	state := with(t, resourceType(t, srv, vaultType), nil, map[string]tftypes.Value{"id": tftypes.NewValue(tftypes.String, "vlt_1")})
	if detail := refusal(t, readVault(t, srv, state, nil).Diagnostics, "400 Bad Request", "not scoped to a workspace"); !strings.HasSuffix(detail, " To manage workspace-level resources with it, set workspace_id in the provider block.") {
		t.Errorf("the error must say how the key reaches workspace-level resources: %s", detail)
	}
	wantRequests(t, api, "a key not scoped to a workspace", "GET /v1/models", "GET /v1/organizations/me", "POST /v1/organizations/workspaces", "GET /v1/vaults/vlt_1")

	_, logged := configureLogged(t, map[string]string{"organization_id": testOrg, "api_key": "key-any", "base_url": api.URL})
	if len(logged) != 1 || !strings.Contains(logged[0], "To manage workspace-level resources, set workspace_id.") {
		t.Errorf("the run must say how the key reaches workspace-level resources, got %q", logged)
	}
}

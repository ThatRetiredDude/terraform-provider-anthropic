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

const (
	storageType = "anthropic_beta_external_storage"
	storageBase = "/v1/organizations/external_storage"
)

// storageAPI stands in for the External Storage routes, for one bucket.
type storageAPI struct {
	*httptest.Server
	t *testing.T
	// id is what the API calls the bucket's storage.
	id string

	mu sync.Mutex
	// storage is nil while the bucket is not registered.
	storage map[string]any
	// refuse answers an activation in place of activating the storage.
	refuse http.HandlerFunc
	// unread answers a read in place of the storage.
	unread   http.HandlerFunc
	requests []string
}

func newStorageAPI(t *testing.T, id string) *storageAPI {
	t.Helper()
	api := &storageAPI{t: t, id: id}
	api.Server = httptest.NewServer(api)
	t.Cleanup(api.Close)
	return api
}

func (api *storageAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")
	w.Header().Set("anthropic-organization-id", testOrg)
	if !strings.HasPrefix(r.URL.Path, storageBase) {
		_, _ = w.Write([]byte(`{"data":[],"has_more":false}`))
		return
	}
	api.mu.Lock()
	defer api.mu.Unlock()
	request := r.Method + " " + strings.TrimPrefix(r.URL.Path, storageBase)
	api.requests = append(api.requests, request)
	if betas := r.Header.Get("anthropic-beta"); !strings.Contains(betas, "efs-2026-10-01") {
		api.t.Errorf("%s: anthropic-beta = %q", request, betas)
	}
	switch {
	case request == "POST " && api.storage == nil:
		api.storage = map[string]any{}
		if err := json.NewDecoder(r.Body).Decode(&api.storage); err != nil {
			api.t.Error(err)
		}
		for k, v := range map[string]any{
			"id": api.id, "type": "external_storage", "status": map[string]any{"type": "pending_configuration"}, "setup_template_version": nil,
			"created_at": "2026-11-01T00:00:00Z", "updated_at": "2026-11-01T00:00:00Z",
		} {
			api.storage[k] = v
		}
	case request == "POST ":
		storageError(http.StatusConflict, `{"type":"invalid_request_error","message":"Your organization already has External Storage for this bucket.","details":{"error_code":"storage_already_registered"}}`)(w, r)
		return
	case api.storage == nil:
		storageError(http.StatusNotFound, `{"type":"not_found_error","message":"not found"}`)(w, r)
		return
	case request == "POST /"+api.id+"/activate" && api.refuse != nil:
		api.refuse(w, r)
		return
	case request == "POST /"+api.id+"/activate":
		api.activate("available")
	case request == "POST /"+api.id:
		if err := json.NewDecoder(r.Body).Decode(&api.storage); err != nil {
			api.t.Error(err)
		}
	case request == "DELETE /"+api.id:
		api.storage = nil
		_, _ = w.Write([]byte(`{"id":"` + api.id + `","type":"external_storage_deleted"}`))
		return
	case request == "GET /"+api.id && api.unread != nil:
		api.unread(w, r)
		return
	case request == "GET /"+api.id:
	default:
		api.t.Errorf("unexpected request %s", request)
	}
	_ = json.NewEncoder(w).Encode(api.storage)
}

// activate does what an activation does, and leaves the storage with this kind
// of status. The caller holds mu.
func (api *storageAPI) activate(status string) {
	api.storage["status"] = map[string]any{"type": status, "healthy": true, "last_checked_at": "2026-11-01T00:00:05Z"}
	api.storage["setup_template_version"], api.storage["updated_at"] = "2", "2026-11-01T00:00:05Z"
}

// storageError answers with an error that the client does not send again.
func storageError(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("x-should-retry", "false")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"type":"error","error":` + body + `}`))
	}
}

var failedChecks = storageError(http.StatusBadRequest, `{"type":"invalid_request_error",
	"message":"The storage failed verification and was not activated. `+"`error.details.failed_checks`"+` lists what to fix.",
	"details":{"error_code":"storage_verification_failed","failed_checks":[
		{"check":"trust_ingest_role","role":"ingest","message":"The ingest role must have the setup template's trust policy."},
		{"check":"versioning","role":null,"message":"Versioning must be enabled."}]}}`)

// failedCreate lists the requests of a create whose activation, sent tries times,
// ends in an error: the create then reads the storage.
func failedCreate(id string, tries int) []string {
	return append(append([]string{"POST "}, slices.Repeat([]string{"POST /" + id + "/activate"}, tries)...), "GET /"+id)
}

// activations sets how activations end from now on. A nil refuse lets them pass.
func (api *storageAPI) activations(refuse http.HandlerFunc) {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.refuse = refuse
}

// took checks the requests made since the last call, each without storageBase.
func (api *storageAPI) took(doing string, want ...string) {
	api.t.Helper()
	api.mu.Lock()
	defer api.mu.Unlock()
	if !slices.Equal(api.requests, want) {
		api.t.Errorf("%s: requests = %q, want %q", doing, api.requests, want)
	}
	api.requests = nil
}

// storageRun drives the real provider's External Storage as Terraform does.
type storageRun struct {
	t   *testing.T
	srv tfprotov6.ProviderServer
	typ tftypes.Type
}

// onPlatform configures the provider for the Claude API, or for Claude Platform
// on AWS with api in place of the gateway.
func (api *storageAPI) onPlatform(t *testing.T, aws bool) storageRun {
	t.Helper()
	ctx := context.Background()
	isolateEnv(t)
	block := map[string]string{"organization_id": testOrg, "api_key": "sk-ant-test", "base_url": api.URL}
	if aws {
		awsCredentials(t)
		routeGatewayTo(t, api.URL)
		block = map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked", "workspace_id": testWorkspace}
	}
	settings := map[string]tftypes.Value{}
	for name, v := range block {
		settings[name] = tftypes.NewValue(tftypes.String, v)
	}
	srv := providerserver.NewProtocol6(internal.NewProviderWithGatewayTransport("test", stubRoutes))()
	configured, err := srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: with(t, internal.ProviderSchema(ctx).Type().TerraformType(ctx), nil, settings)})
	if err != nil || len(protoErrors(configured.Diagnostics)) != 0 {
		t.Fatalf("configure: %v %v", err, protoErrors(configured.Diagnostics))
	}
	return storageRun{t, srv, resourceType(t, srv, storageType)}
}

// config names the bucket, and the storage if name is not empty.
func (run storageRun) config(name string) *tfprotov6.DynamicValue {
	run.t.Helper()
	text := func(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }
	provider := run.typ.(tftypes.Object).AttributeTypes["provider_config"].(tftypes.Object)
	attrs := map[string]tftypes.Value{"provider_config": tftypes.NewValue(provider, map[string]tftypes.Value{
		"aws": tftypes.NewValue(provider.AttributeTypes["aws"], map[string]tftypes.Value{
			"account_id": text("111122223333"), "bucket_name": text("acme-safety-retention"), "region": text("us-east-2"),
		}),
		"gcp": tftypes.NewValue(provider.AttributeTypes["gcp"], nil),
	})}
	if name != "" {
		attrs["display_name"] = text(name)
	}
	return with(run.t, run.typ, nil, attrs)
}

// apply plans and applies a change. proposed is what Terraform would propose:
// the configuration, with the prior state's values where only the API sets them.
func (run storageRun) apply(doing string, prior, proposed, config *tfprotov6.DynamicValue, private []byte) *tfprotov6.ApplyResourceChangeResponse {
	run.t.Helper()
	ctx := context.Background()
	planned, err := run.srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: storageType, PriorState: prior, ProposedNewState: proposed, Config: config, PriorPrivate: private})
	if err != nil || len(protoErrors(planned.Diagnostics)) != 0 {
		run.t.Fatalf("plan to %s: %v %v", doing, err, protoErrors(planned.Diagnostics))
	}
	applied, err := run.srv.ApplyResourceChange(ctx, &tfprotov6.ApplyResourceChangeRequest{TypeName: storageType, PriorState: prior, PlannedState: planned.PlannedState, Config: config, PlannedPrivate: planned.PlannedPrivate})
	if err != nil {
		run.t.Fatalf("%s: %v", doing, err)
	}
	return applied
}

func (run storageRun) create() *tfprotov6.ApplyResourceChangeResponse {
	run.t.Helper()
	return run.apply("create", null(run.t, run.typ), run.config(""), run.config(""), nil)
}

// settled fails unless a refresh and then a plan leave state as it is.
func (run storageRun) settled(state *tfprotov6.DynamicValue, private []byte) {
	run.t.Helper()
	ctx := context.Background()
	read, err := run.srv.ReadResource(ctx, &tfprotov6.ReadResourceRequest{TypeName: storageType, CurrentState: state, Private: private})
	if err != nil || len(protoErrors(read.Diagnostics)) != 0 {
		run.t.Fatalf("read: %v %v", err, protoErrors(read.Diagnostics))
	}
	planned, err := run.srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{TypeName: storageType, PriorState: read.NewState, ProposedNewState: read.NewState, Config: run.config(""), PriorPrivate: read.Private})
	if err != nil || len(protoErrors(planned.Diagnostics)) != 0 {
		run.t.Fatalf("plan: %v %v", err, protoErrors(planned.Diagnostics))
	}
	was := attributes(run.t, run.typ, state)
	for doing, now := range map[string]*tfprotov6.DynamicValue{"a refresh": read.NewState, "a plan": planned.PlannedState} {
		for name, v := range attributes(run.t, run.typ, now) {
			if !v.Equal(was[name]) {
				run.t.Errorf("%s changes %s from %s to %s", doing, name, was[name], v)
			}
		}
	}
}

// status names the kind of status that state holds.
func (run storageRun) status(state *tfprotov6.DynamicValue) string {
	run.t.Helper()
	kinds := map[string]tftypes.Value{}
	if err := attributes(run.t, run.typ, state)["status"].As(&kinds); err != nil {
		run.t.Fatal(err)
	}
	var held []string
	for kind, v := range kinds {
		if !v.IsNull() {
			held = append(held, kind)
		}
	}
	return strings.Join(held, " and ")
}

// A create registers the storage and activates it, and state holds what the
// activation answered. Storage that fails its checks stays in state, where
// Terraform taints it: the next apply destroys it and creates it again.
func TestCreatingExternalStorageActivatesIt(t *testing.T) {
	for platform, id := range map[string]string{"the Claude API": "estrg_01", "AWS": "arn:aws:s3:::acme-safety-retention"} {
		t.Run(platform, func(t *testing.T) {
			api := newStorageAPI(t, id)
			run := api.onPlatform(t, platform == "AWS")

			api.activations(failedChecks)
			failed := run.create()
			api.took("a create that fails its checks", failedCreate(id, 1)...)
			if errs := protoErrors(failed.Diagnostics); !slices.Equal(errs, []string{"Anthropic API error: 400 Bad Request"}) {
				t.Fatalf("errors = %q", errs)
			}
			for _, want := range []string{
				"  trust_ingest_role (ingest): The ingest role must have the setup\n  template's trust policy.\n",
				"  versioning: Versioning must be enabled.\n",
				"\nActivating the storage failed. It stays registered, and Terraform marks it as tainted",
			} {
				if detail := failed.Diagnostics[0].Detail; !strings.Contains(detail, want) {
					t.Errorf("the error lacks %q:\n%s", want, detail)
				}
			}
			if got := text(t, attributes(t, run.typ, failed.NewState)["id"]); got != id {
				t.Fatalf("id in state = %s", got)
			}
			if got := run.status(failed.NewState); got != "pending_configuration" {
				t.Errorf("status = %s", got)
			}
			run.settled(failed.NewState, failed.Private)
			api.took("a refresh and a plan", "GET /"+id)

			api.activations(nil)
			destroyed := run.apply("destroy", failed.NewState, null(t, run.typ), null(t, run.typ), failed.Private)
			if errs := protoErrors(destroyed.Diagnostics); len(errs) != 0 {
				t.Fatalf("destroy: %q", errs)
			}
			created := run.create()
			if errs := protoErrors(created.Diagnostics); len(errs) != 0 {
				t.Fatalf("create: %q", errs)
			}
			api.took("the replacement", "DELETE /"+id, "POST ", "POST /"+id+"/activate")
			state := attributes(t, run.typ, created.NewState)
			if got := run.status(created.NewState); got != "available" {
				t.Errorf("status = %s", got)
			}
			if version, updated := text(t, state["setup_template_version"]), text(t, state["updated_at"]); version != "2" || updated != "2026-11-01T00:00:05Z" {
				t.Errorf("setup_template_version = %s and updated_at = %s are not the activation's", version, updated)
			}
			run.settled(created.NewState, created.Private)
			api.took("a refresh and a plan", "GET /"+id)
		})
	}
}

// noAnswer holds the ends of an activation that don't say whether it took effect.
var noAnswer = map[string]struct {
	refuse   http.HandlerFunc
	tries    int
	summary  string
	detailed string
}{
	"no verdict": {
		refuse: func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("retry-after", "0")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"overloaded_error","message":"Service temporarily unavailable. Please try again later."}}`))
		},
		tries: 3, summary: "Anthropic API error: 503 Service Unavailable", detailed: "  Service temporarily unavailable. Please try again later.\n",
	},
	"an answer cut off": {
		refuse: func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("x-should-retry", "false")
			w.Header().Set("content-length", "1")
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		},
		tries: 1, summary: "Request to the Anthropic API failed", detailed: "unexpected EOF",
	},
	"an answer that is not the API's": {
		refuse: func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`<html>`)) },
		tries:  1, summary: "Unexpected response from the Anthropic API", detailed: "is empty or is not JSON",
	},
}

// Whatever stops an activation, the storage is registered by then, so it has to
// be in state. Only failed checks say anything about the bucket.
func TestExternalStorageThatIsNotActivatedStaysInState(t *testing.T) {
	for name, tc := range noAnswer {
		t.Run(name, func(t *testing.T) {
			api := newStorageAPI(t, "estrg_01")
			run := api.onPlatform(t, false)
			api.activations(tc.refuse)
			failed := run.create()
			api.took("create", failedCreate("estrg_01", tc.tries)...)
			if errs := protoErrors(failed.Diagnostics); !slices.Equal(errs, []string{tc.summary}) {
				t.Fatalf("errors = %q", errs)
			}
			detail := failed.Diagnostics[0].Detail
			if !strings.Contains(detail, tc.detailed) || !strings.Contains(detail, "\nActivating the storage failed.") {
				t.Errorf("the error lacks %q or what happens next:\n%s", tc.detailed, detail)
			}
			if got := text(t, attributes(t, run.typ, failed.NewState)["id"]); got != "estrg_01" {
				t.Errorf("id in state = %s", got)
			}
		})
	}
}

// An activation can take effect though its answer never arrives. The create then
// reads storage that is activated, and succeeds with what it read, so Terraform
// does not replace storage that works.
func TestAnActivationWhoseAnswerIsLostStillCounts(t *testing.T) {
	for name, tc := range noAnswer {
		for _, status := range []string{"available", "active"} {
			t.Run(name+", "+status, func(t *testing.T) {
				api := newStorageAPI(t, "estrg_01")
				run := api.onPlatform(t, false)
				api.activations(func(w http.ResponseWriter, r *http.Request) {
					api.activate(status)
					tc.refuse(w, r)
				})
				created := run.create()
				api.took("create", failedCreate("estrg_01", tc.tries)...)
				if errs := protoErrors(created.Diagnostics); len(errs) != 0 {
					t.Fatalf("create: %q", errs)
				}
				if got := run.status(created.NewState); got != status {
					t.Errorf("status = %s", got)
				}
				state := attributes(t, run.typ, created.NewState)
				if version, updated := text(t, state["setup_template_version"]), text(t, state["updated_at"]); version != "2" || updated != "2026-11-01T00:00:05Z" {
					t.Errorf("setup_template_version = %s and updated_at = %s are not the activation's", version, updated)
				}
				run.settled(created.NewState, created.Private)
				api.took("a refresh and a plan", "GET /estrg_01")
			})
		}
	}
}

// If the read fails as well, the error is still the activation's own.
func TestAFailedReadLeavesTheActivationsError(t *testing.T) {
	api := newStorageAPI(t, "estrg_01")
	run := api.onPlatform(t, false)
	api.unread = storageError(http.StatusInternalServerError, `{"type":"api_error","message":"Internal server error"}`)
	api.activations(failedChecks)
	failed := run.create()
	api.took("create", failedCreate("estrg_01", 1)...)
	if errs := protoErrors(failed.Diagnostics); !slices.Equal(errs, []string{"Anthropic API error: 400 Bad Request"}) {
		t.Fatalf("errors = %q", errs)
	}
	if detail := failed.Diagnostics[0].Detail; !strings.Contains(detail, "  versioning: Versioning must be enabled.\n") || strings.Contains(detail, "Internal server error") {
		t.Errorf("the error is not the activation's:\n%s", detail)
	}
	if got := run.status(failed.NewState); got != "pending_configuration" {
		t.Errorf("status = %s", got)
	}
}

// Storage that is imported before it is activated plans no change, and an update
// leaves it as it is.
func TestOnlyACreateActivatesExternalStorage(t *testing.T) {
	api := newStorageAPI(t, "estrg_01")
	run := api.onPlatform(t, false)
	api.activations(failedChecks)
	run.create()
	api.activations(nil)
	api.took("create", failedCreate("estrg_01", 1)...)

	imported, err := run.srv.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{TypeName: storageType, ID: "estrg_01"})
	if err != nil || len(protoErrors(imported.Diagnostics)) != 0 {
		t.Fatalf("import: %v %v", err, protoErrors(imported.Diagnostics))
	}
	state, private := imported.ImportedResources[0].State, imported.ImportedResources[0].Private
	run.settled(state, private)
	api.took("an import, a refresh and a plan", "GET /estrg_01", "GET /estrg_01")

	named := with(t, run.typ, state, map[string]tftypes.Value{"display_name": tftypes.NewValue(tftypes.String, "retention")})
	renamed := run.apply("rename", state, named, run.config("retention"), private)
	if errs := protoErrors(renamed.Diagnostics); len(errs) != 0 {
		t.Fatalf("rename: %q", errs)
	}
	api.took("a rename", "POST /estrg_01")
	if got := run.status(renamed.NewState); got != "pending_configuration" {
		t.Errorf("status = %s", got)
	}
}

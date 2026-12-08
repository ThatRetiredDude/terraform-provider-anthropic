// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_workspace_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_workspace"
)

const (
	stored = `{
	"id": "wrkspc_01", "name": "old", "tags": {"team": "sdk", "owner": "a"},
	"display_color": "#DAA351", "archived_at": null, "compartment_id": "c",
	"created_at": "2026-11-06T00:00:00Z",
	"data_residency": {"workspace_geo": "us", "allowed_inference_geos": "unrestricted", "default_inference_geo": "global"},
	"inference_data_privacy": {"human_review": {"type": "enabled"}, "safeguards_storage": {"type": "internal"}, "transcripts_storage": {"type": "internal"}}
}`
	oldName, newName       = `"name": "old"`, `"name": "new"`
	oldTags, newTags       = `{"team": "sdk", "owner": "a"}`, `{"team": "sdk", "owner": "b"}`
	oldStorage, newStorage = `"safeguards_storage": {"type": "internal"}`, `"safeguards_storage": {"type": "external", "external_storage_id": "arn:aws:s3:::acme-safety-retention"}`

	sentTags    = `{"tags":{"owner":"b"}}`
	sentStorage = `"inference_data_privacy":{"safeguards_storage":{"external_storage_id":"arn:aws:s3:::acme-safety-retention","type":"external"}}`
)

// edit returns stored with each old replaced by the new that follows it.
func edit(oldNew ...string) string {
	for i := 0; i < len(oldNew); i += 2 {
		if !strings.Contains(stored, oldNew[i]) {
			panic(oldNew[i])
		}
	}
	return strings.NewReplacer(oldNew...).Replace(stored)
}

func model(t *testing.T, body string) *beta_workspace.BetaWorkspaceModel {
	t.Helper()
	m := &beta_workspace.BetaWorkspaceModel{}
	if err := apijson.Unmarshal([]byte(body), m); err != nil {
		t.Fatal(err)
	}
	m.DeletionProtection = types.BoolValue(false)
	return m
}

// update applies one change through a server that answers failAt, counted from
// one, with a 400, and returns the bodies it received and the update's response.
func update(t *testing.T, p platform.Platform, state, plan *beta_workspace.BetaWorkspaceModel, failAt int) ([]string, *resource.UpdateResponse) {
	t.Helper()
	ctx := context.Background()
	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(body))
		w.Header().Set("content-type", "application/json")
		if len(bodies) == failAt {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"refused"}}`))
			return
		}
		_, _ = w.Write([]byte(stored))
	}))
	t.Cleanup(server.Close)

	client := anthropic.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("key"), option.WithMaxRetries(0))
	r := beta_workspace.NewResource()
	r.(platform.Aware).UsePlatform(p)
	r.(resource.ResourceWithConfigure).Configure(ctx, resource.ConfigureRequest{ProviderData: &client}, &resource.ConfigureResponse{})

	schema := beta_workspace.ResourceSchema(ctx)
	null := tftypes.NewValue(schema.Type().TerraformType(ctx), nil)
	priorState := tfsdk.State{Schema: schema, Raw: null}
	if diags := priorState.Set(ctx, state); diags.HasError() {
		t.Fatal(diags)
	}
	plannedState := tfsdk.Plan{Schema: schema, Raw: null}
	if diags := plannedState.Set(ctx, plan); diags.HasError() {
		t.Fatal(diags)
	}
	// The framework starts a response from the prior state.
	resp := &resource.UpdateResponse{State: priorState}
	r.Update(ctx, resource.UpdateRequest{Plan: plannedState, State: priorState}, resp)
	return bodies, resp
}

func TestAWSUpdateKeepsTagsAlone(t *testing.T) {
	for _, tc := range []struct {
		name string
		plan string
		want []string
	}{
		{"tags and name", edit(oldTags, newTags, oldName, newName), []string{sentTags, `{"name":"new"}`}},
		{"tags and storage", edit(oldTags, newTags, oldStorage, newStorage), []string{sentTags, `{` + sentStorage + `}`}},
		{"tags", edit(oldTags, newTags), []string{sentTags}},
		{"a removed tag", edit(oldTags, `{"team": "sdk"}`), []string{`{"tags":{"owner":null}}`}},
		{"name", edit(oldName, newName), []string{`{"name":"new"}`}},
		{"name and storage", edit(oldName, newName, oldStorage, newStorage), []string{`{` + sentStorage + `,"name":"new"}`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bodies, resp := update(t, platform.AWS, model(t, stored), model(t, tc.plan), 0)
			if resp.Diagnostics.HasError() {
				t.Fatal(resp.Diagnostics)
			}
			if strings.Join(bodies, "\n") != strings.Join(tc.want, "\n") {
				t.Errorf("bodies = %q, want %q", bodies, tc.want)
			}
		})
	}
}

// Removing every tag leaves a plan with no tags at all, which still has to reach
// the API as deletions.
func TestAWSUpdateRemovesEveryTag(t *testing.T) {
	plan := model(t, edit(oldName, newName))
	plan.Tags = customfield.NullMap[types.String](context.Background())
	bodies, resp := update(t, platform.AWS, model(t, stored), plan, 0)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if want := []string{`{"tags":{"owner":null,"team":null}}`, `{"name":"new"}`}; strings.Join(bodies, "\n") != strings.Join(want, "\n") {
		t.Errorf("bodies = %q, want %q", bodies, want)
	}
}

// Going between empty tags and no tags changes the plan but no field of the body,
// and the API refuses an empty body. State takes the planned tags and keeps the rest.
func TestAnUpdateWithNothingToSendSendsNothing(t *testing.T) {
	ctx := context.Background()
	empty, none := customfield.NewMapMust(ctx, map[string]types.String{}), customfield.NullMap[types.String](ctx)
	for _, p := range []platform.Platform{platform.FirstParty, platform.AWS} {
		for name, tags := range map[string][2]customfield.Map[types.String]{
			"empty tags to none": {empty, none},
			"no tags to empty":   {none, empty},
		} {
			t.Run(string(p)+", "+name, func(t *testing.T) {
				state, plan := model(t, stored), model(t, stored)
				state.Tags, plan.Tags = tags[0], tags[1]
				bodies, resp := update(t, p, state, plan, 0)
				if resp.Diagnostics.HasError() {
					t.Fatal(resp.Diagnostics)
				}
				if len(bodies) != 0 {
					t.Errorf("bodies = %q", bodies)
				}
				want := tfsdk.State{Schema: resp.State.Schema, Raw: resp.State.Raw}
				if diags := want.Set(ctx, plan); diags.HasError() {
					t.Fatal(diags)
				}
				if !resp.State.Raw.Equal(want.Raw) {
					t.Errorf("state = %s, want the plan, %s", resp.State.Raw, want.Raw)
				}
			})
		}
	}
}

// State keeps the prior values, so the next refresh finds what an earlier request
// changed and the next plan holds only the rest.
func TestAWSUpdateStopsAtAFailedRequestAndKeepsPriorState(t *testing.T) {
	for _, failAt := range []int{1, 2} {
		bodies, resp := update(t, platform.AWS, model(t, stored), model(t, edit(oldTags, newTags, oldName, newName)), failAt)
		if !resp.Diagnostics.HasError() {
			t.Fatalf("the failure of request %d was not reported", failAt)
		}
		if len(bodies) != failAt {
			t.Errorf("failing request %d: bodies = %q", failAt, bodies)
		}
		var got beta_workspace.BetaWorkspaceModel
		if diags := resp.State.Get(context.Background(), &got); diags.HasError() {
			t.Fatal(diags)
		}
		if got.Name.ValueString() != "old" {
			t.Errorf("state name = %q", got.Name.ValueString())
		}
	}
}

func TestOffAWSAnUpdateStaysOneRequest(t *testing.T) {
	bodies, resp := update(t, platform.FirstParty, model(t, stored), model(t, edit(oldTags, newTags, oldName, newName, oldStorage, newStorage)), 0)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if want := `{` + sentStorage + `,"name":"new","tags":{"owner":"b"}}`; len(bodies) != 1 || bodies[0] != want {
		t.Errorf("bodies = %q, want %q", bodies, want)
	}
}

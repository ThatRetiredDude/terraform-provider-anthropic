// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_workspace

import (
	"context"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/deletionprotection"
	"github.com/anthropics/terraform-provider-anthropic/internal/importpath"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/plancheck"
	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigure = (*BetaWorkspaceResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaWorkspaceResource)(nil)
var _ resource.ResourceWithImportState = (*BetaWorkspaceResource)(nil)
var _ platform.Aware = (*BetaWorkspaceResource)(nil)

var protection = deletionprotection.Kind{
	Noun: "workspace",
	Verb: "archive",
	Loss: "Archiving a workspace cannot be undone, and it deactivates every API key in the workspace.",
}

func NewResource() resource.Resource {
	return &BetaWorkspaceResource{}
}

type BetaWorkspaceResource struct {
	client   *anthropic.Client
	platform platform.Platform
}

func (r *BetaWorkspaceResource) UsePlatform(p platform.Platform) {
	r.platform = p
}

func (r *BetaWorkspaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_workspace"
}

func (r *BetaWorkspaceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *BetaWorkspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaWorkspaceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	dataBytes, err := data.MarshalJSON()
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
		return
	}
	var bytes []byte
	_, err = r.client.Beta.Organization.Workspaces.New(
		ctx,
		anthropic.BetaOrganizationWorkspaceNewParams{
			Betas: customfield.Strings(data.Betas),
		},
		option.WithRequestBody("application/json", dataBytes),
		option.WithResponseBodyInto(&bytes),
	)
	if err != nil {
		resp.Diagnostics.Append(apierror.ExplainCreate(ctx, err, dataBytes)...)
		return
	}
	err = apijson.UnmarshalComputed(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.ExplainCreate(ctx, err, dataBytes)...)
		return
	}
	apijson.ResolveUnknowns(ctx, &data)

	if data.ID.IsNull() {
		resp.Diagnostics.Append(apierror.ExplainCreate(ctx, apierror.ErrNoID, nil)...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaWorkspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state *BetaWorkspaceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	plannedPrivacy := data.InferenceDataPrivacy

	// With nothing to write, the read is what tries the new list on the API.
	betasOnly := deletionprotection.NothingElseChanged(req.Plan.Raw, req.State.Raw, "betas")
	if !data.Betas.Equal(state.Betas) && (betasOnly || state.InferenceDataPrivacy.IsNull()) {
		var bytes []byte
		_, err := r.client.Beta.Organization.Workspaces.Get(
			ctx,
			data.ID.ValueString(),
			anthropic.BetaOrganizationWorkspaceGetParams{
				Betas: customfield.Strings(data.Betas),
			},
			option.WithResponseBodyInto(&bytes),
		)
		if err != nil {
			resp.Diagnostics.Append(apierror.Explain(err, nil)...)
			return
		}
		// The new list can be the first to return inference_data_privacy, as after
		// an import. The members the workspace already has then need no write.
		// Nothing else is taken from this read: the plan never saw it.
		if state.InferenceDataPrivacy.IsNull() {
			for _, model := range []*BetaWorkspaceModel{data, state} {
				read := BetaWorkspaceModel{InferenceDataPrivacy: model.InferenceDataPrivacy}
				if err := apijson.UnmarshalComputed(bytes, &read); err != nil {
					resp.Diagnostics.Append(apierror.Explain(err, nil)...)
					return
				}
				model.InferenceDataPrivacy = read.InferenceDataPrivacy
			}
		}
	}

	if betasOnly {
		// Nothing is written to the API here, and state may not hold an unknown value.
		data.DeletionProtection = types.BoolValue(deletionprotection.IsProtected(data.DeletionProtection))
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	bodies, err := r.updateBodies(*data, *state)
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
		return
	}
	// A failure after the first body leaves state as it was: the next refresh
	// finds what that body changed, so the next plan holds only the rest.
	for _, dataBytes := range bodies {
		var bytes []byte
		_, err = r.client.Beta.Organization.Workspaces.Update(
			ctx,
			data.ID.ValueString(),
			anthropic.BetaOrganizationWorkspaceUpdateParams{
				Betas: customfield.Strings(data.Betas),
			},
			option.WithRequestBody("application/json", dataBytes),
			option.WithResponseBodyInto(&bytes),
		)
		if err != nil {
			resp.Diagnostics.Append(apierror.Explain(err, dataBytes)...)
			return
		}
		err = apijson.UnmarshalComputed(bytes, &data)
		if err != nil {
			resp.Diagnostics.Append(apierror.Explain(err, dataBytes)...)
			return
		}
	}
	apijson.ResolveUnknowns(ctx, &data)
	// A plan made without a refresh can promise no value where a response has one.
	// The next refresh reads it.
	if plannedPrivacy.IsNull() {
		data.InferenceDataPrivacy = plannedPrivacy
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaWorkspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaWorkspaceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	var bytes []byte
	_, err := r.client.Beta.Organization.Workspaces.Get(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationWorkspaceGetParams{
			Betas: customfield.Strings(data.Betas),
		},
		option.WithResponseInto(&res),
		option.WithResponseBodyInto(&bytes),
	)
	if res != nil && res.StatusCode == 404 {
		resp.Diagnostics.AddWarning("Resource not found", "The resource was not found on the server and will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	err = apijson.Unmarshal(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	apijson.ResolveUnknowns(ctx, &data)
	if !data.ArchivedAt.IsNull() && !data.ArchivedAt.IsUnknown() {
		resp.Diagnostics.AddWarning("Resource archived", "The resource was archived outside Terraform and will be removed from state.")
		resp.State.RemoveResource(ctx)
		return
	}
	// State from before the attribute existed holds null: record the default.
	data.DeletionProtection = types.BoolValue(deletionprotection.IsProtected(data.DeletionProtection))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaWorkspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaWorkspaceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if deletionprotection.IsProtected(data.DeletionProtection) {
		resp.Diagnostics.AddError(protection.Summary(), protection.DeleteRefused())
		return
	}

	res := new(http.Response)
	_, err := r.client.Beta.Organization.Workspaces.Archive(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationWorkspaceArchiveParams{
			Betas: customfield.Strings(data.Betas),
		},
		option.WithResponseBodyInto(&res),
	)
	if res != nil && res.StatusCode == 404 {
		err = nil // already deleted out of band: destroy is idempotent
	}
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaWorkspaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(BetaWorkspaceModel)

	path := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<workspace_id>",
		&path,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(path)
	data.DeletionProtection = types.BoolValue(deletionprotection.Default)

	var bytes []byte
	_, err := r.client.Beta.Organization.Workspaces.Get(
		ctx,
		path,
		anthropic.BetaOrganizationWorkspaceGetParams{},
		option.WithResponseBodyInto(&bytes),
	)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	err = apijson.Unmarshal(bytes, &data)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	apijson.ResolveUnknowns(ctx, &data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaWorkspaceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	protection.CheckPlan(ctx, req, resp)
	type_helpers.UseStateForUnknownNested(ctx, req, resp, type_helpers.NestedPlan{Identity: []string{"inference_data_privacy.safeguards_storage.external.external_storage_id", "inference_data_privacy.transcripts_storage.external.external_storage_id"}})
	// Before planPrivacy, which can make a plan that writes nothing look like one that does.
	if !deletionprotection.NothingElseChanged(resp.Plan.Raw, req.State.Raw, "betas") {
		plancheck.NullValues(ctx, req, resp, "tags")
	}
	planPrivacy(ctx, req, resp)
}

// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_claude_tag_bundle_target

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/terraform-provider-anthropic/internal/apierror"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/importpath"
	"github.com/anthropics/terraform-provider-anthropic/internal/logging"
	"github.com/anthropics/terraform-provider-anthropic/internal/providerdata"
	"github.com/anthropics/terraform-provider-anthropic/internal/takeover"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigure = (*BetaClaudeTagBundleTargetResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaClaudeTagBundleTargetResource)(nil)
var _ resource.ResourceWithImportState = (*BetaClaudeTagBundleTargetResource)(nil)

func NewResource() resource.Resource {
	return &BetaClaudeTagBundleTargetResource{}
}

type BetaClaudeTagBundleTargetResource struct {
	client *anthropic.Client
}

func (r *BetaClaudeTagBundleTargetResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_claude_tag_bundle_target"
}

func (r *BetaClaudeTagBundleTargetResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *BetaClaudeTagBundleTargetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaClaudeTagBundleTargetModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	dataBytes, err := data.MarshalJSON()
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
		return
	}
	place := r.lockTarget(data)
	defer place.Unlock()
	var bytes []byte
	_, err = r.client.Beta.Organization.ClaudeTag.Bundles.Targets.New(
		ctx,
		data.BundleID.ValueString(),
		anthropic.BetaOrganizationClaudeTagBundleTargetNewParams{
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
	apijson.ResolveUnknowns(ctx, &data)

	if data.ID.IsNull() {
		resp.Diagnostics.Append(apierror.Explain(apierror.ErrNoID, nil)...)
		return
	}
	resp.Diagnostics.Append(place.Created(ctx, data.ID.ValueString(), resp.Private)...)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeTagBundleTargetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *BetaClaudeTagBundleTargetModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Beta.Organization.ClaudeTag.Bundles.Targets.Get(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationClaudeTagBundleTargetGetParams{
			BundleID: data.BundleID.ValueString(),
			Betas:    customfield.Strings(data.Betas),
		},
	)
	if err != nil {
		resp.Diagnostics.Append(apierror.Explain(err, nil)...)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeTagBundleTargetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaClaudeTagBundleTargetModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	var bytes []byte
	_, err := r.client.Beta.Organization.ClaudeTag.Bundles.Targets.Get(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationClaudeTagBundleTargetGetParams{
			BundleID: data.BundleID.ValueString(),
			Betas:    customfield.Strings(data.Betas),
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
	r.lockTarget(data).Refreshed(data.ID.ValueString())

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaClaudeTagBundleTargetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaClaudeTagBundleTargetModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	place := r.lockTarget(data)
	defer place.Unlock()
	if place.Taken(ctx, data.ID.ValueString(), req.Private) {
		return
	}

	res := new(http.Response)
	_, err := r.client.Beta.Organization.ClaudeTag.Bundles.Targets.Delete(
		ctx,
		data.ID.ValueString(),
		anthropic.BetaOrganizationClaudeTagBundleTargetDeleteParams{
			BundleID: data.BundleID.ValueString(),
			Betas:    customfield.Strings(data.Betas),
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

func (r *BetaClaudeTagBundleTargetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(BetaClaudeTagBundleTargetModel)

	path_bundle_id := ""
	path_target_id := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<bundle_id>/<target_id>",
		&path_bundle_id,
		&path_target_id,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.BundleID = types.StringValue(path_bundle_id)
	data.ID = types.StringValue(path_target_id)

	var bytes []byte
	_, err := r.client.Beta.Organization.ClaudeTag.Bundles.Targets.Get(
		ctx,
		path_target_id,
		anthropic.BetaOrganizationClaudeTagBundleTargetGetParams{
			BundleID: path_bundle_id,
		},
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

var targetTypes = []string{"slack_channel", "slack_workspace"}

func (r *BetaClaudeTagBundleTargetResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	// The API takes these spellings only, and the old target is deleted before it says so.
	// A validator would also stop `terraform destroy -refresh=false`.
	var typ types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("type"), &typ)...)
	for _, want := range targetTypes {
		if typ.ValueString() != want && strings.EqualFold(typ.ValueString(), want) {
			resp.Diagnostics.AddAttributeError(path.Root("type"), "Invalid type", fmt.Sprintf("Write the type in lower case: %q.", want))
		}
	}
}

func (r *BetaClaudeTagBundleTargetResource) lockTarget(data *BetaClaudeTagBundleTargetModel) *takeover.Place {
	return takeover.Lock(r.client, "claude_tag_bundle_target", data.BundleID.ValueString(), data.SlackChannelID.ValueString(), data.SlackWorkspaceID.ValueString())
}

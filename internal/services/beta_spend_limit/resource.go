// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_spend_limit

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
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
	type_helpers "github.com/anthropics/terraform-provider-anthropic/internal/types"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigure = (*BetaSpendLimitResource)(nil)
var _ resource.ResourceWithModifyPlan = (*BetaSpendLimitResource)(nil)
var _ resource.ResourceWithImportState = (*BetaSpendLimitResource)(nil)

func NewResource() resource.Resource {
	return &BetaSpendLimitResource{}
}

type BetaSpendLimitResource struct {
	client *anthropic.Client
}

func (r *BetaSpendLimitResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_beta_spend_limit"
}

func (r *BetaSpendLimitResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	client := providerdata.As[anthropic.Client](req.ProviderData, &resp.Diagnostics)
	if client == nil {
		return
	}

	r.client = client
}

func (r *BetaSpendLimitResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data *BetaSpendLimitModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	dataBytes, err := data.MarshalJSON()
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
		return
	}
	place := r.lockScope(data.Scope)
	defer place.Unlock()
	var bytes []byte
	_, err = r.client.Beta.Organization.SpendLimits.Set(
		ctx,
		anthropic.BetaOrganizationSpendLimitSetParams{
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

func (r *BetaSpendLimitResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data *BetaSpendLimitModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if type_helpers.EqualIgnoringVolatile(req.Plan.Raw, req.State.Raw, "betas") {
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	var state *BetaSpendLimitModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	dataBytes, err := data.MarshalJSONForUpdate(*state)
	if err != nil {
		resp.Diagnostics.AddError("failed to serialize http request", logging.ErrorDetail(err, nil))
		return
	}
	var bytes []byte
	_, err = r.client.Beta.Organization.SpendLimits.Set(
		ctx,
		anthropic.BetaOrganizationSpendLimitSetParams{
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

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaSpendLimitResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data *BetaSpendLimitModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	res := new(http.Response)
	var bytes []byte
	_, err := r.client.Beta.Organization.SpendLimits.Get(
		ctx,
		data.ID.ValueString(),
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
	r.lockScope(data.Scope).Refreshed(data.ID.ValueString())

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *BetaSpendLimitResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data *BetaSpendLimitModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	place := r.lockScope(data.Scope)
	defer place.Unlock()
	if place.Taken(ctx, data.ID.ValueString(), req.Private) {
		return
	}

	res := new(http.Response)
	_, err := r.client.Beta.Organization.SpendLimits.Delete(
		ctx,
		data.ID.ValueString(),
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

func (r *BetaSpendLimitResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	var data = new(BetaSpendLimitModel)

	path := ""
	diags := importpath.ParseImportID(
		req.ID,
		"<spend_limit_id>",
		&path,
	)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.ID = types.StringValue(path)

	var bytes []byte
	_, err := r.client.Beta.Organization.SpendLimits.Get(
		ctx,
		path,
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

func (r *BetaSpendLimitResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	type_helpers.UseStateForUnknownNested(ctx, req, resp, type_helpers.NestedPlan{Identity: []string{"scope.user.user_id", "scope.workspace.workspace_id"}})
	if type_helpers.EqualIgnoringVolatile(resp.Plan.Raw, req.State.Raw, "betas") {
		return
	}
	checkValues(ctx, resp)
	type_helpers.ReplanVolatile(ctx, req, resp, "is_enabled", "updated_at", "auto_raise")
}

var wholeNumber = regexp.MustCompile(`^[0-9]{1,19}$`)

var periods = []string{"daily", "monthly", "weekly"}

// checkValues refuses a value that the API refuses, before a replacement deletes
// the old limit. A validator would also stop `terraform destroy -refresh=false`.
func checkValues(ctx context.Context, resp *resource.ModifyPlanResponse) {
	if resp.Plan.Raw.IsNull() {
		return
	}
	var amount, period types.String
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root("amount"), &amount)...)
	resp.Diagnostics.Append(resp.Plan.GetAttribute(ctx, path.Root("period"), &period)...)
	switch v := amount.ValueString(); {
	case amount.IsUnknown():
	case !wholeNumber.MatchString(v):
		resp.Diagnostics.AddAttributeError(path.Root("amount"), "Invalid amount", fmt.Sprintf(`Write the amount as a whole number in minor units, with at most 19 digits: "50000" is $500.00. Got %q.`, v))
	case len(v) > 1 && v[0] == '0':
		// Leading zeros apply, so they only get a warning. "00" is stored as "0".
		stored := strings.TrimLeft(v[:len(v)-1], "0") + v[len(v)-1:]
		resp.Diagnostics.AddAttributeWarning(path.Root("amount"), "Amount has leading zeros", fmt.Sprintf("The API stores %q as %q, so every plan will show a change. Write %q.", v, stored, stored))
	}
	for _, want := range periods {
		if period.ValueString() != want && strings.EqualFold(period.ValueString(), want) {
			resp.Diagnostics.AddAttributeError(path.Root("period"), "Invalid period", fmt.Sprintf("Write the period in lower case: %q.", want))
		}
	}
}

// lockScope leaves the period out: a create's plan may not know it yet.
func (r *BetaSpendLimitResource) lockScope(scope *BetaSpendLimitScopeModel) *takeover.Place {
	var id types.String
	switch {
	case scope == nil:
	case scope.User != nil:
		id = scope.User.UserID
	case scope.Workspace != nil:
		id = scope.Workspace.WorkspaceID
	}
	return takeover.Lock(r.client, "spend_limit", id.ValueString())
}

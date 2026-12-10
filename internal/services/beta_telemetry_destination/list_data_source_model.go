// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_telemetry_destination

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaTelemetryDestinationsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaTelemetryDestinationsItemsDataSourceModel] `json:"data,computed"`
}

type BetaTelemetryDestinationsDataSourceModel struct {
	WorkspaceIDs customfield.List[types.String]                                              `tfsdk:"workspace_ids" query:"workspace_ids,optional"`
	Betas        customfield.List[types.String]                                              `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems     types.Int64                                                                 `tfsdk:"max_items"`
	Items        customfield.NestedObjectList[BetaTelemetryDestinationsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaTelemetryDestinationsDataSourceModel) toListParams(ctx context.Context) (params anthropic.BetaOrganizationTelemetryDestinationListParams, diags diag.Diagnostics) {
	mWorkspaceIDs := []string{}
	diags.Append(m.WorkspaceIDs.ElementsAs(ctx, &mWorkspaceIDs, true)...)
	if diags.HasError() {
		return
	}

	params = anthropic.BetaOrganizationTelemetryDestinationListParams{
		WorkspaceIDs: mWorkspaceIDs,
		Betas:        customfield.Strings(m.Betas),
	}

	return
}

type BetaTelemetryDestinationsItemsDataSourceModel struct {
	ID             types.String                                                                     `tfsdk:"id" json:"id,computed"`
	CreatedAt      timetypes.RFC3339                                                                `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DeliveryHealth customfield.NestedObject[BetaTelemetryDestinationsDeliveryHealthDataSourceModel] `tfsdk:"delivery_health" json:"delivery_health,computed"`
	DisplayName    types.String                                                                     `tfsdk:"display_name" json:"display_name,computed"`
	EndpointURL    types.String                                                                     `tfsdk:"endpoint_url" json:"endpoint_url,computed"`
	HeaderNames    customfield.List[types.String]                                                   `tfsdk:"header_names" json:"header_names,computed"`
	State          customfield.NestedObject[BetaTelemetryDestinationsStateDataSourceModel]          `tfsdk:"state" json:"state,computed"`
	Traces         customfield.NestedObject[BetaTelemetryDestinationsTracesDataSourceModel]         `tfsdk:"traces" json:"traces,computed"`
	UpdatedAt      timetypes.RFC3339                                                                `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Workspaces     customfield.NestedObject[BetaTelemetryDestinationsWorkspacesDataSourceModel]     `tfsdk:"workspaces" json:"workspaces,computed"`
}

type BetaTelemetryDestinationsDeliveryHealthDataSourceModel struct {
	LastError     types.String                                                                           `tfsdk:"last_error" json:"last_error,computed"`
	LastErrorAt   timetypes.RFC3339                                                                      `tfsdk:"last_error_at" json:"last_error_at,computed" format:"date-time"`
	LastSuccessAt timetypes.RFC3339                                                                      `tfsdk:"last_success_at" json:"last_success_at,computed" format:"date-time"`
	Traces        customfield.NestedObject[BetaTelemetryDestinationsDeliveryHealthTracesDataSourceModel] `tfsdk:"traces" json:"traces,computed"`
}

type BetaTelemetryDestinationsDeliveryHealthTracesDataSourceModel struct {
	LastError     types.String      `tfsdk:"last_error" json:"last_error,computed"`
	LastErrorAt   timetypes.RFC3339 `tfsdk:"last_error_at" json:"last_error_at,computed" format:"date-time"`
	LastSuccessAt timetypes.RFC3339 `tfsdk:"last_success_at" json:"last_success_at,computed" format:"date-time"`
}

type BetaTelemetryDestinationsStateDataSourceModel struct {
	Enabled  *BetaTelemetryDestinationsStateDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaTelemetryDestinationsStateDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaTelemetryDestinationsStateDataSourceModelEnabled struct {
}

type BetaTelemetryDestinationsStateDataSourceModelDisabled struct {
	Reason customfield.NestedObject[BetaTelemetryDestinationsStateDisabledReasonDataSourceModel] `tfsdk:"reason" json:"reason,computed"`
}

type BetaTelemetryDestinationsStateDisabledReasonDataSourceModel struct {
	Caller           *BetaTelemetryDestinationsStateDisabledReasonDataSourceModelCaller           `tfsdk:"caller" json:"caller,computed"`
	SustainedFailure *BetaTelemetryDestinationsStateDisabledReasonDataSourceModelSustainedFailure `tfsdk:"sustained_failure" json:"sustained_failure,computed"`
	InvalidAddress   *BetaTelemetryDestinationsStateDisabledReasonDataSourceModelInvalidAddress   `tfsdk:"invalid_address" json:"invalid_address,computed"`
	Redirect         *BetaTelemetryDestinationsStateDisabledReasonDataSourceModelRedirect         `tfsdk:"redirect" json:"redirect,computed"`
}

type BetaTelemetryDestinationsStateDisabledReasonDataSourceModelCaller struct {
}

type BetaTelemetryDestinationsStateDisabledReasonDataSourceModelSustainedFailure struct {
}

type BetaTelemetryDestinationsStateDisabledReasonDataSourceModelInvalidAddress struct {
}

type BetaTelemetryDestinationsStateDisabledReasonDataSourceModelRedirect struct {
}

type BetaTelemetryDestinationsTracesDataSourceModel struct {
	ContentMode     types.String `tfsdk:"content_mode" json:"content_mode,computed"`
	Enabled         types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	EndpointURL     types.String `tfsdk:"endpoint_url" json:"endpoint_url,computed"`
	MaxContentBytes types.Int64  `tfsdk:"max_content_bytes" json:"max_content_bytes,computed"`
}

type BetaTelemetryDestinationsWorkspacesDataSourceModel struct {
	All     *BetaTelemetryDestinationsWorkspacesDataSourceModelAll     `tfsdk:"all" json:"all,computed"`
	Include *BetaTelemetryDestinationsWorkspacesDataSourceModelInclude `tfsdk:"include" json:"include,computed"`
	Exclude *BetaTelemetryDestinationsWorkspacesDataSourceModelExclude `tfsdk:"exclude" json:"exclude,computed"`
}

type BetaTelemetryDestinationsWorkspacesDataSourceModelAll struct {
}

type BetaTelemetryDestinationsWorkspacesDataSourceModelInclude struct {
}

type BetaTelemetryDestinationsWorkspacesDataSourceModelExclude struct {
}

func (u *BetaTelemetryDestinationsStateDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "enabled":
		u.Disabled = nil
		if u.Enabled == nil {
			u.Enabled = new(BetaTelemetryDestinationsStateDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaTelemetryDestinationsStateDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaTelemetryDestinationsStateDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Enabled != nil:
		return apijson.UnmarshalComputed(raw, u.Enabled)
	case u.Disabled != nil:
		return apijson.UnmarshalComputed(raw, u.Disabled)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaTelemetryDestinationsStateDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaTelemetryDestinationsStateDataSourceModel](state)
	switch {
	case u.Enabled != nil:
		return apijson.MarshalVariant(u.Enabled, prior, "Enabled", update, "type", "enabled")
	case u.Disabled != nil:
		return apijson.MarshalVariant(u.Disabled, prior, "Disabled", update, "type", "disabled")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaTelemetryDestinationsStateDisabledReasonDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "caller":
		u.SustainedFailure = nil
		u.InvalidAddress = nil
		u.Redirect = nil
		if u.Caller == nil {
			u.Caller = new(BetaTelemetryDestinationsStateDisabledReasonDataSourceModelCaller)
		}
		return apijson.Unmarshal(raw, u.Caller)
	case "sustained_failure":
		u.Caller = nil
		u.InvalidAddress = nil
		u.Redirect = nil
		if u.SustainedFailure == nil {
			u.SustainedFailure = new(BetaTelemetryDestinationsStateDisabledReasonDataSourceModelSustainedFailure)
		}
		return apijson.Unmarshal(raw, u.SustainedFailure)
	case "invalid_address":
		u.Caller = nil
		u.SustainedFailure = nil
		u.Redirect = nil
		if u.InvalidAddress == nil {
			u.InvalidAddress = new(BetaTelemetryDestinationsStateDisabledReasonDataSourceModelInvalidAddress)
		}
		return apijson.Unmarshal(raw, u.InvalidAddress)
	case "redirect":
		u.Caller = nil
		u.SustainedFailure = nil
		u.InvalidAddress = nil
		if u.Redirect == nil {
			u.Redirect = new(BetaTelemetryDestinationsStateDisabledReasonDataSourceModelRedirect)
		}
		return apijson.Unmarshal(raw, u.Redirect)
	default:
		u.Caller = nil
		u.SustainedFailure = nil
		u.InvalidAddress = nil
		u.Redirect = nil
	}
	return nil
}

func (u *BetaTelemetryDestinationsStateDisabledReasonDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Caller != nil:
		return apijson.UnmarshalComputed(raw, u.Caller)
	case u.SustainedFailure != nil:
		return apijson.UnmarshalComputed(raw, u.SustainedFailure)
	case u.InvalidAddress != nil:
		return apijson.UnmarshalComputed(raw, u.InvalidAddress)
	case u.Redirect != nil:
		return apijson.UnmarshalComputed(raw, u.Redirect)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaTelemetryDestinationsStateDisabledReasonDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaTelemetryDestinationsStateDisabledReasonDataSourceModel](state)
	switch {
	case u.Caller != nil:
		return apijson.MarshalVariant(u.Caller, prior, "Caller", update, "type", "caller")
	case u.SustainedFailure != nil:
		return apijson.MarshalVariant(u.SustainedFailure, prior, "SustainedFailure", update, "type", "sustained_failure")
	case u.InvalidAddress != nil:
		return apijson.MarshalVariant(u.InvalidAddress, prior, "InvalidAddress", update, "type", "invalid_address")
	case u.Redirect != nil:
		return apijson.MarshalVariant(u.Redirect, prior, "Redirect", update, "type", "redirect")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaTelemetryDestinationsWorkspacesDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "all":
		u.Include = nil
		u.Exclude = nil
		if u.All == nil {
			u.All = new(BetaTelemetryDestinationsWorkspacesDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "include":
		u.All = nil
		u.Exclude = nil
		if u.Include == nil {
			u.Include = new(BetaTelemetryDestinationsWorkspacesDataSourceModelInclude)
		}
		return apijson.Unmarshal(raw, u.Include)
	case "exclude":
		u.All = nil
		u.Include = nil
		if u.Exclude == nil {
			u.Exclude = new(BetaTelemetryDestinationsWorkspacesDataSourceModelExclude)
		}
		return apijson.Unmarshal(raw, u.Exclude)
	default:
		u.All = nil
		u.Include = nil
		u.Exclude = nil
	}
	return nil
}

func (u *BetaTelemetryDestinationsWorkspacesDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.All != nil:
		return apijson.UnmarshalComputed(raw, u.All)
	case u.Include != nil:
		return apijson.UnmarshalComputed(raw, u.Include)
	case u.Exclude != nil:
		return apijson.UnmarshalComputed(raw, u.Exclude)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaTelemetryDestinationsWorkspacesDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaTelemetryDestinationsWorkspacesDataSourceModel](state)
	switch {
	case u.All != nil:
		return apijson.MarshalVariant(u.All, prior, "All", update, "type", "all")
	case u.Include != nil:
		return apijson.MarshalVariant(u.Include, prior, "Include", update, "type", "include")
	case u.Exclude != nil:
		return apijson.MarshalVariant(u.Exclude, prior, "Exclude", update, "type", "exclude")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

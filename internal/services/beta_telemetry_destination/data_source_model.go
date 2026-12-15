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

type BetaTelemetryDestinationDataSourceModel struct {
	ID             types.String                                                                    `tfsdk:"id" path:"destination_id,computed" json:"id,computed"`
	DestinationID  types.String                                                                    `tfsdk:"destination_id" path:"destination_id,required"`
	Betas          customfield.List[types.String]                                                  `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt      timetypes.RFC3339                                                               `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName    types.String                                                                    `tfsdk:"display_name" json:"display_name,computed"`
	EndpointURL    types.String                                                                    `tfsdk:"endpoint_url" json:"endpoint_url,computed"`
	UpdatedAt      timetypes.RFC3339                                                               `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	HeaderNames    customfield.List[types.String]                                                  `tfsdk:"header_names" json:"header_names,computed"`
	DeliveryHealth customfield.NestedObject[BetaTelemetryDestinationDeliveryHealthDataSourceModel] `tfsdk:"delivery_health" json:"delivery_health,computed"`
	State          customfield.NestedObject[BetaTelemetryDestinationStateDataSourceModel]          `tfsdk:"state" json:"state,computed"`
	Traces         customfield.NestedObject[BetaTelemetryDestinationTracesDataSourceModel]         `tfsdk:"traces" json:"traces,computed"`
	Workspaces     customfield.NestedObject[BetaTelemetryDestinationWorkspacesDataSourceModel]     `tfsdk:"workspaces" json:"workspaces,computed"`
}

func (m *BetaTelemetryDestinationDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaOrganizationTelemetryDestinationGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationTelemetryDestinationGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}

type BetaTelemetryDestinationDeliveryHealthDataSourceModel struct {
	LastError     types.String                                                                          `tfsdk:"last_error" json:"last_error,computed"`
	LastErrorAt   timetypes.RFC3339                                                                     `tfsdk:"last_error_at" json:"last_error_at,computed" format:"date-time"`
	LastSuccessAt timetypes.RFC3339                                                                     `tfsdk:"last_success_at" json:"last_success_at,computed" format:"date-time"`
	Traces        customfield.NestedObject[BetaTelemetryDestinationDeliveryHealthTracesDataSourceModel] `tfsdk:"traces" json:"traces,computed"`
}

type BetaTelemetryDestinationDeliveryHealthTracesDataSourceModel struct {
	LastError     types.String      `tfsdk:"last_error" json:"last_error,computed"`
	LastErrorAt   timetypes.RFC3339 `tfsdk:"last_error_at" json:"last_error_at,computed" format:"date-time"`
	LastSuccessAt timetypes.RFC3339 `tfsdk:"last_success_at" json:"last_success_at,computed" format:"date-time"`
}

type BetaTelemetryDestinationStateDataSourceModel struct {
	Enabled  *BetaTelemetryDestinationStateDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaTelemetryDestinationStateDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaTelemetryDestinationStateDataSourceModelEnabled struct {
}

type BetaTelemetryDestinationStateDataSourceModelDisabled struct {
	Reason customfield.NestedObject[BetaTelemetryDestinationStateDisabledReasonDataSourceModel] `tfsdk:"reason" json:"reason,computed"`
}

type BetaTelemetryDestinationStateDisabledReasonDataSourceModel struct {
	Caller           *BetaTelemetryDestinationStateDisabledReasonDataSourceModelCaller           `tfsdk:"caller" json:"caller,computed"`
	SustainedFailure *BetaTelemetryDestinationStateDisabledReasonDataSourceModelSustainedFailure `tfsdk:"sustained_failure" json:"sustained_failure,computed"`
	InvalidAddress   *BetaTelemetryDestinationStateDisabledReasonDataSourceModelInvalidAddress   `tfsdk:"invalid_address" json:"invalid_address,computed"`
	Redirect         *BetaTelemetryDestinationStateDisabledReasonDataSourceModelRedirect         `tfsdk:"redirect" json:"redirect,computed"`
}

type BetaTelemetryDestinationStateDisabledReasonDataSourceModelCaller struct {
}

type BetaTelemetryDestinationStateDisabledReasonDataSourceModelSustainedFailure struct {
}

type BetaTelemetryDestinationStateDisabledReasonDataSourceModelInvalidAddress struct {
}

type BetaTelemetryDestinationStateDisabledReasonDataSourceModelRedirect struct {
}

type BetaTelemetryDestinationTracesDataSourceModel struct {
	ContentMode     types.String `tfsdk:"content_mode" json:"content_mode,computed"`
	Enabled         types.Bool   `tfsdk:"enabled" json:"enabled,computed"`
	EndpointURL     types.String `tfsdk:"endpoint_url" json:"endpoint_url,computed"`
	MaxContentBytes types.Int64  `tfsdk:"max_content_bytes" json:"max_content_bytes,computed"`
}

type BetaTelemetryDestinationWorkspacesDataSourceModel struct {
	All     *BetaTelemetryDestinationWorkspacesDataSourceModelAll     `tfsdk:"all" json:"all,computed"`
	Include *BetaTelemetryDestinationWorkspacesDataSourceModelInclude `tfsdk:"include" json:"include,computed"`
	Exclude *BetaTelemetryDestinationWorkspacesDataSourceModelExclude `tfsdk:"exclude" json:"exclude,computed"`
}

type BetaTelemetryDestinationWorkspacesDataSourceModelAll struct {
}

type BetaTelemetryDestinationWorkspacesDataSourceModelInclude struct {
}

type BetaTelemetryDestinationWorkspacesDataSourceModelExclude struct {
}

func (u *BetaTelemetryDestinationStateDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaTelemetryDestinationStateDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaTelemetryDestinationStateDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaTelemetryDestinationStateDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaTelemetryDestinationStateDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaTelemetryDestinationStateDataSourceModel](state)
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

func (u *BetaTelemetryDestinationStateDisabledReasonDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Caller = new(BetaTelemetryDestinationStateDisabledReasonDataSourceModelCaller)
		}
		return apijson.Unmarshal(raw, u.Caller)
	case "sustained_failure":
		u.Caller = nil
		u.InvalidAddress = nil
		u.Redirect = nil
		if u.SustainedFailure == nil {
			u.SustainedFailure = new(BetaTelemetryDestinationStateDisabledReasonDataSourceModelSustainedFailure)
		}
		return apijson.Unmarshal(raw, u.SustainedFailure)
	case "invalid_address":
		u.Caller = nil
		u.SustainedFailure = nil
		u.Redirect = nil
		if u.InvalidAddress == nil {
			u.InvalidAddress = new(BetaTelemetryDestinationStateDisabledReasonDataSourceModelInvalidAddress)
		}
		return apijson.Unmarshal(raw, u.InvalidAddress)
	case "redirect":
		u.Caller = nil
		u.SustainedFailure = nil
		u.InvalidAddress = nil
		if u.Redirect == nil {
			u.Redirect = new(BetaTelemetryDestinationStateDisabledReasonDataSourceModelRedirect)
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

func (u *BetaTelemetryDestinationStateDisabledReasonDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaTelemetryDestinationStateDisabledReasonDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaTelemetryDestinationStateDisabledReasonDataSourceModel](state)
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

func (u *BetaTelemetryDestinationWorkspacesDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaTelemetryDestinationWorkspacesDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "include":
		u.All = nil
		u.Exclude = nil
		if u.Include == nil {
			u.Include = new(BetaTelemetryDestinationWorkspacesDataSourceModelInclude)
		}
		return apijson.Unmarshal(raw, u.Include)
	case "exclude":
		u.All = nil
		u.Include = nil
		if u.Exclude == nil {
			u.Exclude = new(BetaTelemetryDestinationWorkspacesDataSourceModelExclude)
		}
		return apijson.Unmarshal(raw, u.Exclude)
	default:
		u.All = nil
		u.Include = nil
		u.Exclude = nil
	}
	return nil
}

func (u *BetaTelemetryDestinationWorkspacesDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaTelemetryDestinationWorkspacesDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaTelemetryDestinationWorkspacesDataSourceModel](state)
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

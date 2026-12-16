// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package telemetry_destination

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type TelemetryDestinationModel struct {
	ID               types.String                                                      `tfsdk:"id" json:"id,computed"`
	EndpointURL      types.String                                                      `tfsdk:"endpoint_url" json:"endpoint_url,required"`
	Workspaces       *TelemetryDestinationWorkspacesModel                              `tfsdk:"workspaces" json:"workspaces,required"`
	DisplayName      types.String                                                      `tfsdk:"display_name" json:"display_name,optional"`
	HeadersWo        customfield.Map[types.String]                                     `tfsdk:"headers_wo" json:"headers,optional,no_refresh,write_only,write_only_keys=header_names"`
	Traces           customfield.NestedObject[TelemetryDestinationTracesModel]         `tfsdk:"traces" json:"traces,computed_optional"`
	CreatedAt        timetypes.RFC3339                                                 `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	UpdatedAt        timetypes.RFC3339                                                 `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	HeaderNames      customfield.List[types.String]                                    `tfsdk:"header_names" json:"header_names,computed"`
	DeliveryHealth   customfield.NestedObject[TelemetryDestinationDeliveryHealthModel] `tfsdk:"delivery_health" json:"delivery_health,computed"`
	State            customfield.NestedObject[TelemetryDestinationStateModel]          `tfsdk:"state" json:"state,computed"`
	HeadersWoVersion types.Int64                                                       `tfsdk:"headers_wo_version"`
}

func (m TelemetryDestinationModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m TelemetryDestinationModel) MarshalJSONForUpdate(state TelemetryDestinationModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type TelemetryDestinationWorkspacesModel struct {
	All     *TelemetryDestinationWorkspacesModelAll     `tfsdk:"all" json:"all,optional"`
	Include *TelemetryDestinationWorkspacesModelInclude `tfsdk:"include" json:"include,optional"`
	Exclude *TelemetryDestinationWorkspacesModelExclude `tfsdk:"exclude" json:"exclude,optional"`
}

type TelemetryDestinationWorkspacesModelAll struct {
}

type TelemetryDestinationWorkspacesModelInclude struct {
	WorkspaceIDs customfield.Set[types.String] `tfsdk:"workspace_ids" json:"workspace_ids,optional,no_refresh"`
}

type TelemetryDestinationWorkspacesModelExclude struct {
	WorkspaceIDs customfield.Set[types.String] `tfsdk:"workspace_ids" json:"workspace_ids,optional,no_refresh"`
}

type TelemetryDestinationTracesModel struct {
	ContentMode     types.String `tfsdk:"content_mode" json:"content_mode,computed_optional"`
	Enabled         types.Bool   `tfsdk:"enabled" json:"enabled,computed_optional"`
	EndpointURL     types.String `tfsdk:"endpoint_url" json:"endpoint_url,optional"`
	MaxContentBytes types.Int64  `tfsdk:"max_content_bytes" json:"max_content_bytes,optional"`
}

type TelemetryDestinationDeliveryHealthModel struct {
	Traces customfield.NestedObject[TelemetryDestinationDeliveryHealthTracesModel] `tfsdk:"traces" json:"traces,computed"`
}

type TelemetryDestinationDeliveryHealthTracesModel struct {
	LastError     types.String      `tfsdk:"last_error" json:"last_error,computed"`
	LastErrorAt   timetypes.RFC3339 `tfsdk:"last_error_at" json:"last_error_at,computed" format:"date-time"`
	LastSuccessAt timetypes.RFC3339 `tfsdk:"last_success_at" json:"last_success_at,computed" format:"date-time"`
}

type TelemetryDestinationStateModel struct {
	Enabled  *TelemetryDestinationStateModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *TelemetryDestinationStateModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type TelemetryDestinationStateModelEnabled struct {
}

type TelemetryDestinationStateModelDisabled struct {
	Reason customfield.NestedObject[TelemetryDestinationStateDisabledReasonModel] `tfsdk:"reason" json:"reason,computed"`
}

type TelemetryDestinationStateDisabledReasonModel struct {
	Caller           *TelemetryDestinationStateDisabledReasonModelCaller           `tfsdk:"caller" json:"caller,computed"`
	SustainedFailure *TelemetryDestinationStateDisabledReasonModelSustainedFailure `tfsdk:"sustained_failure" json:"sustained_failure,computed"`
	InvalidAddress   *TelemetryDestinationStateDisabledReasonModelInvalidAddress   `tfsdk:"invalid_address" json:"invalid_address,computed"`
	Redirect         *TelemetryDestinationStateDisabledReasonModelRedirect         `tfsdk:"redirect" json:"redirect,computed"`
}

type TelemetryDestinationStateDisabledReasonModelCaller struct {
}

type TelemetryDestinationStateDisabledReasonModelSustainedFailure struct {
}

type TelemetryDestinationStateDisabledReasonModelInvalidAddress struct {
}

type TelemetryDestinationStateDisabledReasonModelRedirect struct {
}

func (u *TelemetryDestinationWorkspacesModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(TelemetryDestinationWorkspacesModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "include":
		u.All = nil
		u.Exclude = nil
		if u.Include == nil {
			u.Include = new(TelemetryDestinationWorkspacesModelInclude)
		}
		return apijson.Unmarshal(raw, u.Include)
	case "exclude":
		u.All = nil
		u.Include = nil
		if u.Exclude == nil {
			u.Exclude = new(TelemetryDestinationWorkspacesModelExclude)
		}
		return apijson.Unmarshal(raw, u.Exclude)
	default:
		u.All = nil
		u.Include = nil
		u.Exclude = nil
	}
	return nil
}

func (u *TelemetryDestinationWorkspacesModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u TelemetryDestinationWorkspacesModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[TelemetryDestinationWorkspacesModel](state)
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

func (u *TelemetryDestinationStateModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(TelemetryDestinationStateModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(TelemetryDestinationStateModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *TelemetryDestinationStateModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u TelemetryDestinationStateModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[TelemetryDestinationStateModel](state)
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

func (u *TelemetryDestinationStateDisabledReasonModel) UnmarshalJSON(raw []byte) error {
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
			u.Caller = new(TelemetryDestinationStateDisabledReasonModelCaller)
		}
		return apijson.Unmarshal(raw, u.Caller)
	case "sustained_failure":
		u.Caller = nil
		u.InvalidAddress = nil
		u.Redirect = nil
		if u.SustainedFailure == nil {
			u.SustainedFailure = new(TelemetryDestinationStateDisabledReasonModelSustainedFailure)
		}
		return apijson.Unmarshal(raw, u.SustainedFailure)
	case "invalid_address":
		u.Caller = nil
		u.SustainedFailure = nil
		u.Redirect = nil
		if u.InvalidAddress == nil {
			u.InvalidAddress = new(TelemetryDestinationStateDisabledReasonModelInvalidAddress)
		}
		return apijson.Unmarshal(raw, u.InvalidAddress)
	case "redirect":
		u.Caller = nil
		u.SustainedFailure = nil
		u.InvalidAddress = nil
		if u.Redirect == nil {
			u.Redirect = new(TelemetryDestinationStateDisabledReasonModelRedirect)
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

func (u *TelemetryDestinationStateDisabledReasonModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u TelemetryDestinationStateDisabledReasonModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[TelemetryDestinationStateDisabledReasonModel](state)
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

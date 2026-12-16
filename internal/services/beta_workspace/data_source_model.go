// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_workspace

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

type BetaWorkspaceDataSourceModel struct {
	ID                   types.String                                                               `tfsdk:"id" path:"workspace_id,computed" json:"id,computed"`
	WorkspaceID          types.String                                                               `tfsdk:"workspace_id" path:"workspace_id,required"`
	Betas                customfield.List[types.String]                                             `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt           timetypes.RFC3339                                                          `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CompartmentID        types.String                                                               `tfsdk:"compartment_id" json:"compartment_id,computed"`
	CreatedAt            timetypes.RFC3339                                                          `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayColor         types.String                                                               `tfsdk:"display_color" json:"display_color,computed"`
	ExternalKeyID        types.String                                                               `tfsdk:"external_key_id" json:"external_key_id,computed"`
	Name                 types.String                                                               `tfsdk:"name" json:"name,computed"`
	UserProfileID        types.String                                                               `tfsdk:"user_profile_id" json:"user_profile_id,computed"`
	Tags                 customfield.Map[types.String]                                              `tfsdk:"tags" json:"tags,computed"`
	DataResidency        customfield.NestedObject[BetaWorkspaceDataResidencyDataSourceModel]        `tfsdk:"data_residency" json:"data_residency,computed"`
	InferenceDataPrivacy customfield.NestedObject[BetaWorkspaceInferenceDataPrivacyDataSourceModel] `tfsdk:"inference_data_privacy" json:"inference_data_privacy,computed"`
}

func (m *BetaWorkspaceDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaOrganizationWorkspaceGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationWorkspaceGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	return
}

type BetaWorkspaceDataResidencyDataSourceModel struct {
	AllowedInferenceGeos customfield.List[types.String] `tfsdk:"allowed_inference_geos" json:"allowed_inference_geos,computed,bare_constant=unrestricted"`
	DefaultInferenceGeo  types.String                   `tfsdk:"default_inference_geo" json:"default_inference_geo,computed"`
	WorkspaceGeo         types.String                   `tfsdk:"workspace_geo" json:"workspace_geo,computed"`
}

type BetaWorkspaceInferenceDataPrivacyDataSourceModel struct {
	HumanReview        customfield.NestedObject[BetaWorkspaceInferenceDataPrivacyHumanReviewDataSourceModel]        `tfsdk:"human_review" json:"human_review,computed"`
	SafeguardsStorage  customfield.NestedObject[BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModel]  `tfsdk:"safeguards_storage" json:"safeguards_storage,computed"`
	TranscriptsStorage customfield.NestedObject[BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModel] `tfsdk:"transcripts_storage" json:"transcripts_storage,computed"`
}

type BetaWorkspaceInferenceDataPrivacyHumanReviewDataSourceModel struct {
	Type types.String `tfsdk:"type" json:"type,computed"`
}

type BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModel struct {
	Internal *BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModelInternal `tfsdk:"internal" json:"internal,computed"`
	External *BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModelExternal `tfsdk:"external" json:"external,computed"`
	None     *BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModelNone     `tfsdk:"none" json:"none,computed"`
}

type BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModelInternal struct {
}

type BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModelExternal struct {
	ExternalStorageID types.String `tfsdk:"external_storage_id" json:"external_storage_id,computed"`
}

type BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModelNone struct {
}

type BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModel struct {
	Internal *BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModelInternal `tfsdk:"internal" json:"internal,computed"`
	External *BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModelExternal `tfsdk:"external" json:"external,computed"`
	None     *BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModelNone     `tfsdk:"none" json:"none,computed"`
}

type BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModelInternal struct {
}

type BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModelExternal struct {
	ExternalStorageID types.String `tfsdk:"external_storage_id" json:"external_storage_id,computed"`
}

type BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModelNone struct {
}

func (u *BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "internal":
		u.External = nil
		u.None = nil
		if u.Internal == nil {
			u.Internal = new(BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModelInternal)
		}
		return apijson.Unmarshal(raw, u.Internal)
	case "external":
		u.Internal = nil
		u.None = nil
		if u.External == nil {
			u.External = new(BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModelExternal)
		}
		return apijson.Unmarshal(raw, u.External)
	case "none":
		u.Internal = nil
		u.External = nil
		if u.None == nil {
			u.None = new(BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	default:
		u.Internal = nil
		u.External = nil
		u.None = nil
	}
	return nil
}

func (u *BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Internal != nil:
		return apijson.UnmarshalComputed(raw, u.Internal)
	case u.External != nil:
		return apijson.UnmarshalComputed(raw, u.External)
	case u.None != nil:
		return apijson.UnmarshalComputed(raw, u.None)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModel](state)
	switch {
	case u.Internal != nil:
		return apijson.MarshalVariant(u.Internal, prior, "Internal", update, "type", "internal")
	case u.External != nil:
		return apijson.MarshalVariant(u.External, prior, "External", update, "type", "external")
	case u.None != nil:
		return apijson.MarshalVariant(u.None, prior, "None", update, "type", "none")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "internal":
		u.External = nil
		u.None = nil
		if u.Internal == nil {
			u.Internal = new(BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModelInternal)
		}
		return apijson.Unmarshal(raw, u.Internal)
	case "external":
		u.Internal = nil
		u.None = nil
		if u.External == nil {
			u.External = new(BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModelExternal)
		}
		return apijson.Unmarshal(raw, u.External)
	case "none":
		u.Internal = nil
		u.External = nil
		if u.None == nil {
			u.None = new(BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	default:
		u.Internal = nil
		u.External = nil
		u.None = nil
	}
	return nil
}

func (u *BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Internal != nil:
		return apijson.UnmarshalComputed(raw, u.Internal)
	case u.External != nil:
		return apijson.UnmarshalComputed(raw, u.External)
	case u.None != nil:
		return apijson.UnmarshalComputed(raw, u.None)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModel](state)
	switch {
	case u.Internal != nil:
		return apijson.MarshalVariant(u.Internal, prior, "Internal", update, "type", "internal")
	case u.External != nil:
		return apijson.MarshalVariant(u.External, prior, "External", update, "type", "external")
	case u.None != nil:
		return apijson.MarshalVariant(u.None, prior, "None", update, "type", "none")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

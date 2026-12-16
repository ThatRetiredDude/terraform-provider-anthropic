// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_workspace

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaWorkspacesDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaWorkspacesItemsDataSourceModel] `json:"data,computed"`
}

type BetaWorkspacesDataSourceModel struct {
	IDs             customfield.List[types.String]                                   `tfsdk:"ids" query:"ids,optional"`
	UserProfileIDs  customfield.List[types.String]                                   `tfsdk:"user_profile_ids" query:"user_profile_ids,optional"`
	IncludeArchived types.Bool                                                       `tfsdk:"include_archived" query:"include_archived,computed_optional"`
	IncludeDefault  types.Bool                                                       `tfsdk:"include_default" query:"include_default,computed_optional"`
	Betas           customfield.List[types.String]                                   `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems        types.Int64                                                      `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[BetaWorkspacesItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaWorkspacesDataSourceModel) toListParams(ctx context.Context) (params anthropic.BetaOrganizationWorkspaceListParams, diags diag.Diagnostics) {
	mIDs := []string{}
	diags.Append(m.IDs.ElementsAs(ctx, &mIDs, true)...)
	if diags.HasError() {
		return
	}
	mUserProfileIDs := []string{}
	diags.Append(m.UserProfileIDs.ElementsAs(ctx, &mUserProfileIDs, true)...)
	if diags.HasError() {
		return
	}

	params = anthropic.BetaOrganizationWorkspaceListParams{
		IDs:            mIDs,
		UserProfileIDs: mUserProfileIDs,
		Betas:          customfield.Strings(m.Betas),
		Limit:          anthropic.Int(1000),
	}

	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}
	if !m.IncludeDefault.IsNull() {
		params.IncludeDefault = param.NewOpt(m.IncludeDefault.ValueBool())
	}

	return
}

type BetaWorkspacesItemsDataSourceModel struct {
	ID                   types.String                                                                `tfsdk:"id" json:"id,computed"`
	ArchivedAt           timetypes.RFC3339                                                           `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CompartmentID        types.String                                                                `tfsdk:"compartment_id" json:"compartment_id,computed"`
	CreatedAt            timetypes.RFC3339                                                           `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DataResidency        customfield.NestedObject[BetaWorkspacesDataResidencyDataSourceModel]        `tfsdk:"data_residency" json:"data_residency,computed"`
	DisplayColor         types.String                                                                `tfsdk:"display_color" json:"display_color,computed"`
	ExternalKeyID        types.String                                                                `tfsdk:"external_key_id" json:"external_key_id,computed"`
	Name                 types.String                                                                `tfsdk:"name" json:"name,computed"`
	Tags                 customfield.Map[types.String]                                               `tfsdk:"tags" json:"tags,computed"`
	UserProfileID        types.String                                                                `tfsdk:"user_profile_id" json:"user_profile_id,computed"`
	InferenceDataPrivacy customfield.NestedObject[BetaWorkspacesInferenceDataPrivacyDataSourceModel] `tfsdk:"inference_data_privacy" json:"inference_data_privacy,computed"`
}

type BetaWorkspacesDataResidencyDataSourceModel struct {
	AllowedInferenceGeos customfield.List[types.String] `tfsdk:"allowed_inference_geos" json:"allowed_inference_geos,computed,bare_constant=unrestricted"`
	DefaultInferenceGeo  types.String                   `tfsdk:"default_inference_geo" json:"default_inference_geo,computed"`
	WorkspaceGeo         types.String                   `tfsdk:"workspace_geo" json:"workspace_geo,computed"`
}

type BetaWorkspacesInferenceDataPrivacyDataSourceModel struct {
	HumanReview        customfield.NestedObject[BetaWorkspacesInferenceDataPrivacyHumanReviewDataSourceModel]        `tfsdk:"human_review" json:"human_review,computed"`
	SafeguardsStorage  customfield.NestedObject[BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModel]  `tfsdk:"safeguards_storage" json:"safeguards_storage,computed"`
	TranscriptsStorage customfield.NestedObject[BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModel] `tfsdk:"transcripts_storage" json:"transcripts_storage,computed"`
}

type BetaWorkspacesInferenceDataPrivacyHumanReviewDataSourceModel struct {
	Type types.String `tfsdk:"type" json:"type,computed"`
}

type BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModel struct {
	Internal *BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModelInternal `tfsdk:"internal" json:"internal,computed"`
	External *BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModelExternal `tfsdk:"external" json:"external,computed"`
	None     *BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModelNone     `tfsdk:"none" json:"none,computed"`
}

type BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModelInternal struct {
}

type BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModelExternal struct {
	ExternalStorageID types.String `tfsdk:"external_storage_id" json:"external_storage_id,computed"`
}

type BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModelNone struct {
}

type BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModel struct {
	Internal *BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModelInternal `tfsdk:"internal" json:"internal,computed"`
	External *BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModelExternal `tfsdk:"external" json:"external,computed"`
	None     *BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModelNone     `tfsdk:"none" json:"none,computed"`
}

type BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModelInternal struct {
}

type BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModelExternal struct {
	ExternalStorageID types.String `tfsdk:"external_storage_id" json:"external_storage_id,computed"`
}

type BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModelNone struct {
}

func (u *BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Internal = new(BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModelInternal)
		}
		return apijson.Unmarshal(raw, u.Internal)
	case "external":
		u.Internal = nil
		u.None = nil
		if u.External == nil {
			u.External = new(BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModelExternal)
		}
		return apijson.Unmarshal(raw, u.External)
	case "none":
		u.Internal = nil
		u.External = nil
		if u.None == nil {
			u.None = new(BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	default:
		u.Internal = nil
		u.External = nil
		u.None = nil
	}
	return nil
}

func (u *BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaWorkspacesInferenceDataPrivacySafeguardsStorageDataSourceModel](state)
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

func (u *BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Internal = new(BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModelInternal)
		}
		return apijson.Unmarshal(raw, u.Internal)
	case "external":
		u.Internal = nil
		u.None = nil
		if u.External == nil {
			u.External = new(BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModelExternal)
		}
		return apijson.Unmarshal(raw, u.External)
	case "none":
		u.Internal = nil
		u.External = nil
		if u.None == nil {
			u.None = new(BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	default:
		u.Internal = nil
		u.External = nil
		u.None = nil
	}
	return nil
}

func (u *BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaWorkspacesInferenceDataPrivacyTranscriptsStorageDataSourceModel](state)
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

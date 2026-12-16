// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_workspace

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaWorkspaceModel struct {
	ID                   types.String                                                     `tfsdk:"id" json:"id,computed"`
	Name                 types.String                                                     `tfsdk:"name" json:"name,required"`
	Tags                 customfield.Map[types.String]                                    `tfsdk:"tags" json:"tags,optional"`
	DisplayColor         customfield.CaseInsensitiveString                                `tfsdk:"display_color" json:"display_color,computed_optional"`
	ExternalKeyID        types.String                                                     `tfsdk:"external_key_id" json:"external_key_id,computed_optional"`
	UserProfileID        types.String                                                     `tfsdk:"user_profile_id" json:"user_profile_id,computed_optional"`
	DataResidency        customfield.NestedObject[BetaWorkspaceDataResidencyModel]        `tfsdk:"data_residency" json:"data_residency,computed_optional"`
	InferenceDataPrivacy customfield.NestedObject[BetaWorkspaceInferenceDataPrivacyModel] `tfsdk:"inference_data_privacy" json:"inference_data_privacy,computed_optional"`
	Betas                customfield.List[types.String]                                   `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt           timetypes.RFC3339                                                `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CompartmentID        types.String                                                     `tfsdk:"compartment_id" json:"compartment_id,computed"`
	CreatedAt            timetypes.RFC3339                                                `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

func (m BetaWorkspaceModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaWorkspaceModel) MarshalJSONForUpdate(state BetaWorkspaceModel) (data []byte, err error) {
	return apijson.MarshalForPatch(m, state)
}

type BetaWorkspaceDataResidencyModel struct {
	AllowedInferenceGeos customfield.List[types.String] `tfsdk:"allowed_inference_geos" json:"allowed_inference_geos,computed_optional,bare_constant=unrestricted"`
	DefaultInferenceGeo  types.String                   `tfsdk:"default_inference_geo" json:"default_inference_geo,computed_optional"`
	WorkspaceGeo         types.String                   `tfsdk:"workspace_geo" json:"workspace_geo,computed_optional,create_only"`
}

type BetaWorkspaceInferenceDataPrivacyModel struct {
	HumanReview        customfield.NestedObject[BetaWorkspaceInferenceDataPrivacyHumanReviewModel]        `tfsdk:"human_review" json:"human_review,computed_optional"`
	SafeguardsStorage  customfield.NestedObject[BetaWorkspaceInferenceDataPrivacySafeguardsStorageModel]  `tfsdk:"safeguards_storage" json:"safeguards_storage,computed_optional"`
	TranscriptsStorage customfield.NestedObject[BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModel] `tfsdk:"transcripts_storage" json:"transcripts_storage,computed_optional"`
}

type BetaWorkspaceInferenceDataPrivacyHumanReviewModel struct {
	Type types.String `tfsdk:"type" json:"type,computed_optional"`
}

type BetaWorkspaceInferenceDataPrivacySafeguardsStorageModel struct {
	Internal *BetaWorkspaceInferenceDataPrivacySafeguardsStorageModelInternal `tfsdk:"internal" json:"internal,optional"`
	External *BetaWorkspaceInferenceDataPrivacySafeguardsStorageModelExternal `tfsdk:"external" json:"external,optional"`
	None     *BetaWorkspaceInferenceDataPrivacySafeguardsStorageModelNone     `tfsdk:"none" json:"none,optional"`
}

type BetaWorkspaceInferenceDataPrivacySafeguardsStorageModelInternal struct {
}

type BetaWorkspaceInferenceDataPrivacySafeguardsStorageModelExternal struct {
	ExternalStorageID types.String `tfsdk:"external_storage_id" json:"external_storage_id,optional"`
}

type BetaWorkspaceInferenceDataPrivacySafeguardsStorageModelNone struct {
}

type BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModel struct {
	Internal *BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModelInternal `tfsdk:"internal" json:"internal,optional"`
	External *BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModelExternal `tfsdk:"external" json:"external,optional"`
	None     *BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModelNone     `tfsdk:"none" json:"none,optional"`
}

type BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModelInternal struct {
}

type BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModelExternal struct {
	ExternalStorageID types.String `tfsdk:"external_storage_id" json:"external_storage_id,optional"`
}

type BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModelNone struct {
}

func (u *BetaWorkspaceInferenceDataPrivacySafeguardsStorageModel) UnmarshalJSON(raw []byte) error {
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
			u.Internal = new(BetaWorkspaceInferenceDataPrivacySafeguardsStorageModelInternal)
		}
		return apijson.Unmarshal(raw, u.Internal)
	case "external":
		u.Internal = nil
		u.None = nil
		if u.External == nil {
			u.External = new(BetaWorkspaceInferenceDataPrivacySafeguardsStorageModelExternal)
		}
		return apijson.Unmarshal(raw, u.External)
	case "none":
		u.Internal = nil
		u.External = nil
		if u.None == nil {
			u.None = new(BetaWorkspaceInferenceDataPrivacySafeguardsStorageModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	default:
		u.Internal = nil
		u.External = nil
		u.None = nil
	}
	return nil
}

func (u *BetaWorkspaceInferenceDataPrivacySafeguardsStorageModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaWorkspaceInferenceDataPrivacySafeguardsStorageModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaWorkspaceInferenceDataPrivacySafeguardsStorageModel](state)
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

func (u *BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModel) UnmarshalJSON(raw []byte) error {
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
			u.Internal = new(BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModelInternal)
		}
		return apijson.Unmarshal(raw, u.Internal)
	case "external":
		u.Internal = nil
		u.None = nil
		if u.External == nil {
			u.External = new(BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModelExternal)
		}
		return apijson.Unmarshal(raw, u.External)
	case "none":
		u.Internal = nil
		u.External = nil
		if u.None == nil {
			u.None = new(BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	default:
		u.Internal = nil
		u.External = nil
		u.None = nil
	}
	return nil
}

func (u *BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModel](state)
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

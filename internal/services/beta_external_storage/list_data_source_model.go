// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_external_storage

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

type BetaExternalStoragesDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaExternalStoragesItemsDataSourceModel] `json:"data,computed"`
}

type BetaExternalStoragesDataSourceModel struct {
	UserProfileIDs customfield.List[types.String]                                         `tfsdk:"user_profile_ids" query:"user_profile_ids,optional"`
	Betas          customfield.List[types.String]                                         `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems       types.Int64                                                            `tfsdk:"max_items"`
	Items          customfield.NestedObjectList[BetaExternalStoragesItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaExternalStoragesDataSourceModel) toListParams(ctx context.Context) (params anthropic.BetaOrganizationExternalStorageListParams, diags diag.Diagnostics) {
	mUserProfileIDs := []string{}
	diags.Append(m.UserProfileIDs.ElementsAs(ctx, &mUserProfileIDs, true)...)
	if diags.HasError() {
		return
	}

	params = anthropic.BetaOrganizationExternalStorageListParams{
		UserProfileIDs: mUserProfileIDs,
		Betas:          customfield.Strings(m.Betas),
		Limit:          anthropic.Int(1000),
	}

	return
}

type BetaExternalStoragesItemsDataSourceModel struct {
	ID                   types.String                                                                `tfsdk:"id" json:"id,computed"`
	CreatedAt            timetypes.RFC3339                                                           `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName          types.String                                                                `tfsdk:"display_name" json:"display_name,computed"`
	ProviderConfig       customfield.NestedObject[BetaExternalStoragesProviderConfigDataSourceModel] `tfsdk:"provider_config" json:"provider_config,computed"`
	SetupTemplateVersion types.String                                                                `tfsdk:"setup_template_version" json:"setup_template_version,computed"`
	Status               customfield.NestedObject[BetaExternalStoragesStatusDataSourceModel]         `tfsdk:"status" json:"status,computed"`
	UpdatedAt            timetypes.RFC3339                                                           `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	UserProfileID        types.String                                                                `tfsdk:"user_profile_id" json:"user_profile_id,computed"`
}

type BetaExternalStoragesProviderConfigDataSourceModel struct {
	AWS *BetaExternalStoragesProviderConfigDataSourceModelAWS `tfsdk:"aws" json:"aws,computed"`
	GCP *BetaExternalStoragesProviderConfigDataSourceModelGCP `tfsdk:"gcp" json:"gcp,computed"`
}

type BetaExternalStoragesProviderConfigDataSourceModelAWS struct {
	AccountID  types.String `tfsdk:"account_id" json:"account_id,computed"`
	BucketName types.String `tfsdk:"bucket_name" json:"bucket_name,computed"`
	Region     types.String `tfsdk:"region" json:"region,computed"`
}

type BetaExternalStoragesProviderConfigDataSourceModelGCP struct {
	BucketName    types.String `tfsdk:"bucket_name" json:"bucket_name,computed"`
	ProjectNumber types.String `tfsdk:"project_number" json:"project_number,computed"`
	Region        types.String `tfsdk:"region" json:"region,computed"`
}

type BetaExternalStoragesStatusDataSourceModel struct {
	PendingConfiguration *BetaExternalStoragesStatusDataSourceModelPendingConfiguration `tfsdk:"pending_configuration" json:"pending_configuration,computed"`
	Available            *BetaExternalStoragesStatusDataSourceModelAvailable            `tfsdk:"available" json:"available,computed"`
	Active               *BetaExternalStoragesStatusDataSourceModelActive               `tfsdk:"active" json:"active,computed"`
	Draining             *BetaExternalStoragesStatusDataSourceModelDraining             `tfsdk:"draining" json:"draining,computed"`
}

type BetaExternalStoragesStatusDataSourceModelPendingConfiguration struct {
}

type BetaExternalStoragesStatusDataSourceModelAvailable struct {
	Healthy       types.Bool        `tfsdk:"healthy" json:"healthy,computed"`
	LastCheckedAt timetypes.RFC3339 `tfsdk:"last_checked_at" json:"last_checked_at,computed" format:"date-time"`
}

type BetaExternalStoragesStatusDataSourceModelActive struct {
	Healthy       types.Bool        `tfsdk:"healthy" json:"healthy,computed"`
	LastCheckedAt timetypes.RFC3339 `tfsdk:"last_checked_at" json:"last_checked_at,computed" format:"date-time"`
}

type BetaExternalStoragesStatusDataSourceModelDraining struct {
	Healthy        types.Bool        `tfsdk:"healthy" json:"healthy,computed"`
	LastCheckedAt  timetypes.RFC3339 `tfsdk:"last_checked_at" json:"last_checked_at,computed" format:"date-time"`
	RemovalStarted types.Bool        `tfsdk:"removal_started" json:"removal_started,computed"`
}

func (u *BetaExternalStoragesProviderConfigDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "aws":
		u.GCP = nil
		if u.AWS == nil {
			u.AWS = new(BetaExternalStoragesProviderConfigDataSourceModelAWS)
		}
		return apijson.Unmarshal(raw, u.AWS)
	case "gcp":
		u.AWS = nil
		if u.GCP == nil {
			u.GCP = new(BetaExternalStoragesProviderConfigDataSourceModelGCP)
		}
		return apijson.Unmarshal(raw, u.GCP)
	default:
		u.AWS = nil
		u.GCP = nil
	}
	return nil
}

func (u *BetaExternalStoragesProviderConfigDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AWS != nil:
		return apijson.UnmarshalComputed(raw, u.AWS)
	case u.GCP != nil:
		return apijson.UnmarshalComputed(raw, u.GCP)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaExternalStoragesProviderConfigDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaExternalStoragesProviderConfigDataSourceModel](state)
	switch {
	case u.AWS != nil:
		return apijson.MarshalVariant(u.AWS, prior, "AWS", update, "type", "aws")
	case u.GCP != nil:
		return apijson.MarshalVariant(u.GCP, prior, "GCP", update, "type", "gcp")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaExternalStoragesStatusDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "pending_configuration":
		u.Available = nil
		u.Active = nil
		u.Draining = nil
		if u.PendingConfiguration == nil {
			u.PendingConfiguration = new(BetaExternalStoragesStatusDataSourceModelPendingConfiguration)
		}
		return apijson.Unmarshal(raw, u.PendingConfiguration)
	case "available":
		u.PendingConfiguration = nil
		u.Active = nil
		u.Draining = nil
		if u.Available == nil {
			u.Available = new(BetaExternalStoragesStatusDataSourceModelAvailable)
		}
		return apijson.Unmarshal(raw, u.Available)
	case "active":
		u.PendingConfiguration = nil
		u.Available = nil
		u.Draining = nil
		if u.Active == nil {
			u.Active = new(BetaExternalStoragesStatusDataSourceModelActive)
		}
		return apijson.Unmarshal(raw, u.Active)
	case "draining":
		u.PendingConfiguration = nil
		u.Available = nil
		u.Active = nil
		if u.Draining == nil {
			u.Draining = new(BetaExternalStoragesStatusDataSourceModelDraining)
		}
		return apijson.Unmarshal(raw, u.Draining)
	default:
		u.PendingConfiguration = nil
		u.Available = nil
		u.Active = nil
		u.Draining = nil
	}
	return nil
}

func (u *BetaExternalStoragesStatusDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.PendingConfiguration != nil:
		return apijson.UnmarshalComputed(raw, u.PendingConfiguration)
	case u.Available != nil:
		return apijson.UnmarshalComputed(raw, u.Available)
	case u.Active != nil:
		return apijson.UnmarshalComputed(raw, u.Active)
	case u.Draining != nil:
		return apijson.UnmarshalComputed(raw, u.Draining)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaExternalStoragesStatusDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaExternalStoragesStatusDataSourceModel](state)
	switch {
	case u.PendingConfiguration != nil:
		return apijson.MarshalVariant(u.PendingConfiguration, prior, "PendingConfiguration", update, "type", "pending_configuration")
	case u.Available != nil:
		return apijson.MarshalVariant(u.Available, prior, "Available", update, "type", "available")
	case u.Active != nil:
		return apijson.MarshalVariant(u.Active, prior, "Active", update, "type", "active")
	case u.Draining != nil:
		return apijson.MarshalVariant(u.Draining, prior, "Draining", update, "type", "draining")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

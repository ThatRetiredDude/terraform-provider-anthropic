// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_external_storage

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaExternalStorageModel struct {
	ID                   types.String                                             `tfsdk:"id" json:"id,computed"`
	ProviderConfig       *BetaExternalStorageProviderConfigModel                  `tfsdk:"provider_config" json:"provider_config,required,create_only"`
	UserProfileID        types.String                                             `tfsdk:"user_profile_id" json:"user_profile_id,optional,create_only"`
	DisplayName          types.String                                             `tfsdk:"display_name" json:"display_name,optional"`
	Betas                customfield.List[types.String]                           `tfsdk:"betas" header:"anthropic-beta,optional"`
	CreatedAt            timetypes.RFC3339                                        `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	SetupTemplateVersion types.String                                             `tfsdk:"setup_template_version" json:"setup_template_version,computed"`
	UpdatedAt            timetypes.RFC3339                                        `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Status               customfield.NestedObject[BetaExternalStorageStatusModel] `tfsdk:"status" json:"status,computed"`
}

func (m BetaExternalStorageModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaExternalStorageModel) MarshalJSONForUpdate(state BetaExternalStorageModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type BetaExternalStorageProviderConfigModel struct {
	AWS *BetaExternalStorageProviderConfigModelAWS `tfsdk:"aws" json:"aws,optional"`
	GCP *BetaExternalStorageProviderConfigModelGCP `tfsdk:"gcp" json:"gcp,optional"`
}

type BetaExternalStorageProviderConfigModelAWS struct {
	AccountID  types.String `tfsdk:"account_id" json:"account_id,optional"`
	BucketName types.String `tfsdk:"bucket_name" json:"bucket_name,optional"`
	Region     types.String `tfsdk:"region" json:"region,optional"`
}

type BetaExternalStorageProviderConfigModelGCP struct {
	BucketName    types.String `tfsdk:"bucket_name" json:"bucket_name,optional"`
	ProjectNumber types.String `tfsdk:"project_number" json:"project_number,optional"`
	Region        types.String `tfsdk:"region" json:"region,optional"`
}

type BetaExternalStorageStatusModel struct {
	PendingConfiguration *BetaExternalStorageStatusModelPendingConfiguration `tfsdk:"pending_configuration" json:"pending_configuration,computed"`
	Available            *BetaExternalStorageStatusModelAvailable            `tfsdk:"available" json:"available,computed"`
	Active               *BetaExternalStorageStatusModelActive               `tfsdk:"active" json:"active,computed"`
	Draining             *BetaExternalStorageStatusModelDraining             `tfsdk:"draining" json:"draining,computed"`
}

type BetaExternalStorageStatusModelPendingConfiguration struct {
}

type BetaExternalStorageStatusModelAvailable struct {
	Healthy       types.Bool        `tfsdk:"healthy" json:"healthy,computed"`
	LastCheckedAt timetypes.RFC3339 `tfsdk:"last_checked_at" json:"last_checked_at,computed" format:"date-time"`
}

type BetaExternalStorageStatusModelActive struct {
	Healthy       types.Bool        `tfsdk:"healthy" json:"healthy,computed"`
	LastCheckedAt timetypes.RFC3339 `tfsdk:"last_checked_at" json:"last_checked_at,computed" format:"date-time"`
}

type BetaExternalStorageStatusModelDraining struct {
	Healthy        types.Bool        `tfsdk:"healthy" json:"healthy,computed"`
	LastCheckedAt  timetypes.RFC3339 `tfsdk:"last_checked_at" json:"last_checked_at,computed" format:"date-time"`
	RemovalStarted types.Bool        `tfsdk:"removal_started" json:"removal_started,computed"`
}

func (u *BetaExternalStorageProviderConfigModel) UnmarshalJSON(raw []byte) error {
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
			u.AWS = new(BetaExternalStorageProviderConfigModelAWS)
		}
		return apijson.Unmarshal(raw, u.AWS)
	case "gcp":
		u.AWS = nil
		if u.GCP == nil {
			u.GCP = new(BetaExternalStorageProviderConfigModelGCP)
		}
		return apijson.Unmarshal(raw, u.GCP)
	default:
		u.AWS = nil
		u.GCP = nil
	}
	return nil
}

func (u *BetaExternalStorageProviderConfigModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaExternalStorageProviderConfigModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaExternalStorageProviderConfigModel](state)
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

func (u *BetaExternalStorageStatusModel) UnmarshalJSON(raw []byte) error {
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
			u.PendingConfiguration = new(BetaExternalStorageStatusModelPendingConfiguration)
		}
		return apijson.Unmarshal(raw, u.PendingConfiguration)
	case "available":
		u.PendingConfiguration = nil
		u.Active = nil
		u.Draining = nil
		if u.Available == nil {
			u.Available = new(BetaExternalStorageStatusModelAvailable)
		}
		return apijson.Unmarshal(raw, u.Available)
	case "active":
		u.PendingConfiguration = nil
		u.Available = nil
		u.Draining = nil
		if u.Active == nil {
			u.Active = new(BetaExternalStorageStatusModelActive)
		}
		return apijson.Unmarshal(raw, u.Active)
	case "draining":
		u.PendingConfiguration = nil
		u.Available = nil
		u.Active = nil
		if u.Draining == nil {
			u.Draining = new(BetaExternalStorageStatusModelDraining)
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

func (u *BetaExternalStorageStatusModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaExternalStorageStatusModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaExternalStorageStatusModel](state)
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

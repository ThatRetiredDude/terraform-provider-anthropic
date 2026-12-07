// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package compliance_settings

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/tidwall/gjson"
)

type ComplianceSettingsModel struct {
	State *ComplianceSettingsStateModel `tfsdk:"state" json:"state,required"`
}

func (m ComplianceSettingsModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m ComplianceSettingsModel) MarshalJSONForUpdate(state ComplianceSettingsModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type ComplianceSettingsStateModel struct {
	Enabled  *ComplianceSettingsStateModelEnabled  `tfsdk:"enabled" json:"enabled,optional"`
	Disabled *ComplianceSettingsStateModelDisabled `tfsdk:"disabled" json:"disabled,optional"`
}

type ComplianceSettingsStateModelEnabled struct {
}

type ComplianceSettingsStateModelDisabled struct {
}

func (u *ComplianceSettingsStateModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(ComplianceSettingsStateModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(ComplianceSettingsStateModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *ComplianceSettingsStateModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u ComplianceSettingsStateModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[ComplianceSettingsStateModel](state)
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

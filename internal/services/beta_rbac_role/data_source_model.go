// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_rbac_role

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaRBACRoleDataSourceModel struct {
	ID          types.String                                                `tfsdk:"id" path:"rbac_role_id,computed" json:"id,computed"`
	RBACRoleID  types.String                                                `tfsdk:"rbac_role_id" path:"rbac_role_id,required"`
	CreatedAt   timetypes.RFC3339                                           `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName types.String                                                `tfsdk:"display_name" json:"display_name,computed"`
	UpdatedAt   timetypes.RFC3339                                           `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Source      customfield.NestedObject[BetaRBACRoleSourceDataSourceModel] `tfsdk:"source" json:"source,computed"`
}

type BetaRBACRoleSourceDataSourceModel struct {
	BuiltIn *BetaRBACRoleSourceDataSourceModelBuiltIn `tfsdk:"built_in" json:"built_in,computed"`
	Custom  *BetaRBACRoleSourceDataSourceModelCustom  `tfsdk:"custom" json:"custom,computed"`
}

type BetaRBACRoleSourceDataSourceModelBuiltIn struct {
}

type BetaRBACRoleSourceDataSourceModelCustom struct {
}

func (u *BetaRBACRoleSourceDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "built_in":
		u.Custom = nil
		if u.BuiltIn == nil {
			u.BuiltIn = new(BetaRBACRoleSourceDataSourceModelBuiltIn)
		}
		return apijson.Unmarshal(raw, u.BuiltIn)
	case "custom":
		u.BuiltIn = nil
		if u.Custom == nil {
			u.Custom = new(BetaRBACRoleSourceDataSourceModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.BuiltIn = nil
		u.Custom = nil
	}
	return nil
}

func (u *BetaRBACRoleSourceDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.BuiltIn != nil:
		return apijson.UnmarshalComputed(raw, u.BuiltIn)
	case u.Custom != nil:
		return apijson.UnmarshalComputed(raw, u.Custom)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaRBACRoleSourceDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaRBACRoleSourceDataSourceModel](state)
	switch {
	case u.BuiltIn != nil:
		return apijson.MarshalVariant(u.BuiltIn, prior, "BuiltIn", update, "type", "built_in")
	case u.Custom != nil:
		return apijson.MarshalVariant(u.Custom, prior, "Custom", update, "type", "custom")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

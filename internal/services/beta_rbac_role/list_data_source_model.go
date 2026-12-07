// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_rbac_role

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

type BetaRBACRolesDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaRBACRolesItemsDataSourceModel] `json:"data,computed"`
}

type BetaRBACRolesDataSourceModel struct {
	MaxItems types.Int64                                                     `tfsdk:"max_items"`
	Items    customfield.NestedObjectList[BetaRBACRolesItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaRBACRolesDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaOrganizationRBACRoleListParams, diags diag.Diagnostics) {
	params = anthropic.BetaOrganizationRBACRoleListParams{
		Limit: anthropic.Int(1000),
	}

	return
}

type BetaRBACRolesItemsDataSourceModel struct {
	ID          types.String                                                 `tfsdk:"id" json:"id,computed"`
	CreatedAt   timetypes.RFC3339                                            `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName types.String                                                 `tfsdk:"display_name" json:"display_name,computed"`
	Source      customfield.NestedObject[BetaRBACRolesSourceDataSourceModel] `tfsdk:"source" json:"source,computed"`
	UpdatedAt   timetypes.RFC3339                                            `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

type BetaRBACRolesSourceDataSourceModel struct {
	BuiltIn *BetaRBACRolesSourceDataSourceModelBuiltIn `tfsdk:"built_in" json:"built_in,computed"`
	Custom  *BetaRBACRolesSourceDataSourceModelCustom  `tfsdk:"custom" json:"custom,computed"`
}

type BetaRBACRolesSourceDataSourceModelBuiltIn struct {
}

type BetaRBACRolesSourceDataSourceModelCustom struct {
}

func (u *BetaRBACRolesSourceDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.BuiltIn = new(BetaRBACRolesSourceDataSourceModelBuiltIn)
		}
		return apijson.Unmarshal(raw, u.BuiltIn)
	case "custom":
		u.BuiltIn = nil
		if u.Custom == nil {
			u.Custom = new(BetaRBACRolesSourceDataSourceModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.BuiltIn = nil
		u.Custom = nil
	}
	return nil
}

func (u *BetaRBACRolesSourceDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaRBACRolesSourceDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaRBACRolesSourceDataSourceModel](state)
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

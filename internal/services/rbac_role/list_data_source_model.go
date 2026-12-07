// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rbac_role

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

type RBACRolesDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[RBACRolesItemsDataSourceModel] `json:"data,computed"`
}

type RBACRolesDataSourceModel struct {
	MaxItems types.Int64                                                 `tfsdk:"max_items"`
	Items    customfield.NestedObjectList[RBACRolesItemsDataSourceModel] `tfsdk:"items"`
}

func (m *RBACRolesDataSourceModel) toListParams(_ context.Context) (params anthropic.OrganizationRBACRoleListParams, diags diag.Diagnostics) {
	params = anthropic.OrganizationRBACRoleListParams{
		Limit: anthropic.Int(1000),
	}

	return
}

type RBACRolesItemsDataSourceModel struct {
	ID          types.String                                             `tfsdk:"id" json:"id,computed"`
	CreatedAt   timetypes.RFC3339                                        `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	DisplayName types.String                                             `tfsdk:"display_name" json:"display_name,computed"`
	Source      customfield.NestedObject[RBACRolesSourceDataSourceModel] `tfsdk:"source" json:"source,computed"`
	UpdatedAt   timetypes.RFC3339                                        `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
}

type RBACRolesSourceDataSourceModel struct {
	BuiltIn *RBACRolesSourceDataSourceModelBuiltIn `tfsdk:"built_in" json:"built_in,computed"`
	Custom  *RBACRolesSourceDataSourceModelCustom  `tfsdk:"custom" json:"custom,computed"`
}

type RBACRolesSourceDataSourceModelBuiltIn struct {
}

type RBACRolesSourceDataSourceModelCustom struct {
}

func (u *RBACRolesSourceDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.BuiltIn = new(RBACRolesSourceDataSourceModelBuiltIn)
		}
		return apijson.Unmarshal(raw, u.BuiltIn)
	case "custom":
		u.BuiltIn = nil
		if u.Custom == nil {
			u.Custom = new(RBACRolesSourceDataSourceModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.BuiltIn = nil
		u.Custom = nil
	}
	return nil
}

func (u *RBACRolesSourceDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u RBACRolesSourceDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[RBACRolesSourceDataSourceModel](state)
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

// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_rbac_role

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaRBACRoleDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "ID of the RBAC Role.",
				Computed:    true,
			},
			"rbac_role_id": schema.StringAttribute{
				Description: "ID of the RBAC Role.",
				Required:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "RFC 3339 datetime string indicating when the RBAC Role was created.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"display_name": schema.StringAttribute{
				Description: "Name of the RBAC Role. For a built-in role, this is Anthropic's name for the access that the role grants. Anthropic may change this name, so to keep a lasting reference to a role, store its `id`.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "RFC 3339 datetime string indicating when the RBAC Role was last updated.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"source": schema.SingleNestedAttribute{
				Description: "Whether the RBAC Role is built-in or custom. More values of `type` may be added, so do not treat every role that is not `built_in` as `custom`.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaRBACRoleSourceDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"built_in": schema.SingleNestedAttribute{
						Description: "Anthropic provisions the RBAC Role, and the organization's administrators cannot change or delete it.",
						Computed:    true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("custom")),
						},
						CustomType: customfield.NewNestedObjectType[BetaRBACRoleSourceDataSourceModelBuiltIn](ctx),
						Attributes: map[string]schema.Attribute{},
					},
					"custom": schema.SingleNestedAttribute{
						Description: "The organization's administrators can change and delete the RBAC Role.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[BetaRBACRoleSourceDataSourceModelCustom](ctx),
						Attributes:  map[string]schema.Attribute{},
					},
				},
			},
		},
	}
}

func (d *BetaRBACRoleDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaRBACRoleDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}

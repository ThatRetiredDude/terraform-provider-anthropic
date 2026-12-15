// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package compliance_settings

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ datasource.DataSourceWithConfigValidators = (*ComplianceSettingsDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Whether the Compliance API is turned on for the organization.",
		Attributes: map[string]schema.Attribute{
			"state": schema.SingleNestedAttribute{
				Description: "Whether the Compliance API is enabled for this organization.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[ComplianceSettingsStateDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"enabled": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("disabled")),
						},
						CustomType: customfield.NewNestedObjectType[ComplianceSettingsStateDataSourceModelEnabled](ctx),
						Attributes: map[string]schema.Attribute{},
					},
					"disabled": schema.SingleNestedAttribute{
						Computed:   true,
						CustomType: customfield.NewNestedObjectType[ComplianceSettingsStateDataSourceModelDisabled](ctx),
						Attributes: map[string]schema.Attribute{},
					},
				},
			},
		},
	}
}

func (d *ComplianceSettingsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *ComplianceSettingsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}

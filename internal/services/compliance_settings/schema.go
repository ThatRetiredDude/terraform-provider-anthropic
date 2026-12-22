// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package compliance_settings

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ resource.ResourceWithConfigValidators = (*ComplianceSettingsResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Version:             1,
		MarkdownDescription: "Whether the Compliance API is turned on for the organization.\n\nDestroying this resource removes it from the Terraform state but does not change it in the API. To turn the Compliance API off, apply `state = { disabled = {} }` before you remove the resource.",
		Attributes: map[string]schema.Attribute{
			"state": schema.SingleNestedAttribute{
				Description: "Turns the Compliance API on or off. Turning it off stops activity recording, and missed events can't be recovered.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"enabled": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("disabled")),
						},
						Attributes: map[string]schema.Attribute{},
					},
					"disabled": schema.SingleNestedAttribute{
						Optional:   true,
						Attributes: map[string]schema.Attribute{},
					},
				},
			},
		},
	}
}

func (r *ComplianceSettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *ComplianceSettingsResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}

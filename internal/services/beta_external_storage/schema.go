// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_external_storage

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaExternalStorageResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A storage bucket in your organization's own cloud account. Anthropic writes inference data to it from each workspace it is attached to.\n\nIt needs an organization-level credential. The API returns a 404 if Anthropic has not enabled External Storage for your organization.\n\nA create registers the storage and then activates it, which is when Anthropic checks the bucket. So the bucket and Anthropic's access to it must be set up first: if the same configuration sets them up, make the storage depend on them, by reference or with `depends_on`. To use the storage, attach it to a workspace with `inference_data_privacy` on `anthropic_beta_workspace`.\n\nIf a check fails, the apply fails and shows the failed checks. The storage stays registered, as `pending_configuration`, and Terraform marks it as tainted: the next apply deletes it, registers it again and activates it. Fix what the checks name before that apply. Access to a Google Cloud Storage bucket takes 10 minutes to work after it is granted, so if the apply came sooner, wait and apply again. Leave `create_before_destroy` off, here and on every resource that refers to the storage, because Terraform passes it on: the API refuses to register a bucket twice, so the replacement would fail. `prevent_destroy` refuses the replacement too: remove it for that apply, or activate the storage with the API and run `terraform untaint`.\n\nTerraform activates storage only when it creates it. Storage that is `pending_configuration` when it is imported stays so. Activate it with the API (`POST /v1/organizations/external_storage/{external_storage_id}/activate`, with the resource's `id`), or replace it with `terraform apply -replace`.\n\nThe API refuses to delete storage that is in use. A destroy, or a change that replaces the storage, then fails with the API's message, and Terraform keeps the storage in its state. On `draining` storage a refused delete can start a removal that cannot be undone: `status.draining.removal_started` is then true, and another destroy finishes the removal.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "The External Storage ID, which starts with `estrg_`. Through Claude Platform on AWS, storage whose `provider_config.type` is `aws` has its bucket ARN as its ID instead: `arn:<partition>:s3:::<bucket_name>`, where `<partition>` is the partition of the bucket's region.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"provider_config": schema.SingleNestedAttribute{
				Description: "Cannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
				Required:    true,
				Attributes: map[string]schema.Attribute{
					"aws": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(
								path.MatchRelative().AtName("account_id"),
								path.MatchRelative().AtName("bucket_name"),
								path.MatchRelative().AtName("region"),
							),
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("gcp")),
						},
						Attributes: map[string]schema.Attribute{
							"account_id": schema.StringAttribute{
								Description: "12-digit ID of the AWS account that owns the bucket.",
								Optional:    true,
							},
							"bucket_name": schema.StringAttribute{
								Description: "The bucket's name, without `s3://`: 3 to 63 lower-case letters, digits and hyphens, starting and ending with a letter or digit.",
								Optional:    true,
							},
							"region": schema.StringAttribute{
								Description: "The bucket's AWS region. Activating the storage fails if Anthropic can't use buckets in that region.",
								Optional:    true,
							},
						},
					},
					"gcp": schema.SingleNestedAttribute{
						Optional: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(
								path.MatchRelative().AtName("bucket_name"),
								path.MatchRelative().AtName("project_number"),
								path.MatchRelative().AtName("region"),
							),
						},
						Attributes: map[string]schema.Attribute{
							"bucket_name": schema.StringAttribute{
								Description: "The bucket's name, without `gs://`: 3 to 63 lower-case letters, digits and hyphens, starting and ending with a letter or digit. It can't start with `goog` or contain `google`.",
								Optional:    true,
							},
							"project_number": schema.StringAttribute{
								Description: "Project number, not project ID, of the Google Cloud project that holds the bucket.",
								Optional:    true,
							},
							"region": schema.StringAttribute{
								Description: "The bucket's Google Cloud region, such as `us-east5`: one of the single regions that the setup guide lists. Dual-regions and multi-regions aren't supported.",
								Optional:    true,
							},
						},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.RequiresReplace()},
			},
			"user_profile_id": schema.StringAttribute{
				Description:   "The user profile to bind the storage to. It can't be changed later. The storage can be attached only to Workspaces with this profile, and the bucket's setup must name the same ID.\nCannot be updated in place: changing it replaces (destroys and re-creates) the resource.",
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"display_name": schema.StringAttribute{
				Description: "Human-friendly display name.",
				Optional:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `efs-2026-10-01` (always sent) and the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"setup_template_version": schema.StringAttribute{
				Description:   "The version of Anthropic's setup template whose IAM role names this storage was found to use at activation. Null if no version was recorded, as for storage not yet activated or not on S3.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"status": schema.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[BetaExternalStorageStatusModel](ctx),
				Attributes: map[string]schema.Attribute{
					"pending_configuration": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.ExactlyOneOf(
								path.MatchRelative().AtParent().AtName("available"),
								path.MatchRelative().AtParent().AtName("active"),
								path.MatchRelative().AtParent().AtName("draining"),
							),
						},
						CustomType: customfield.NewNestedObjectType[BetaExternalStorageStatusModelPendingConfiguration](ctx),
						Attributes: map[string]schema.Attribute{},
					},
					"available": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("healthy"), path.MatchRelative().AtName("last_checked_at")),
						},
						CustomType: customfield.NewNestedObjectType[BetaExternalStorageStatusModelAvailable](ctx),
						Attributes: map[string]schema.Attribute{
							"healthy": schema.BoolAttribute{
								Description: "Whether the bucket passed its latest recorded check. It can stay `true` after the bucket stops working, so don't use it for monitoring.",
								Computed:    true,
							},
							"last_checked_at": schema.StringAttribute{
								Description: "When the bucket's latest recorded check ran, in RFC 3339.",
								Computed:    true,
								CustomType:  timetypes.RFC3339Type{},
							},
						},
					},
					"active": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("healthy"), path.MatchRelative().AtName("last_checked_at")),
						},
						CustomType: customfield.NewNestedObjectType[BetaExternalStorageStatusModelActive](ctx),
						Attributes: map[string]schema.Attribute{
							"healthy": schema.BoolAttribute{
								Description: "Whether the bucket passed its latest recorded check. It can stay `true` after the bucket stops working, so don't use it for monitoring.",
								Computed:    true,
							},
							"last_checked_at": schema.StringAttribute{
								Description: "When the bucket's latest recorded check ran, in RFC 3339.",
								Computed:    true,
								CustomType:  timetypes.RFC3339Type{},
							},
						},
					},
					"draining": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("healthy"), path.MatchRelative().AtName("last_checked_at")),
						},
						CustomType: customfield.NewNestedObjectType[BetaExternalStorageStatusModelDraining](ctx),
						Attributes: map[string]schema.Attribute{
							"healthy": schema.BoolAttribute{
								Description: "Whether the bucket passed its latest recorded check. It can stay `true` after the bucket stops working, so don't use it for monitoring.",
								Computed:    true,
							},
							"last_checked_at": schema.StringAttribute{
								Description: "When the bucket's latest recorded check ran, in RFC 3339.",
								Computed:    true,
								CustomType:  timetypes.RFC3339Type{},
							},
							"removal_started": schema.BoolAttribute{
								Description: "True once a delete has started removing this storage, which can't be undone. It then can't be attached, and another delete finishes the removal.",
								Computed:    true,
								Default:     booldefault.StaticBool(false),
							},
						},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaExternalStorageResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaExternalStorageResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}

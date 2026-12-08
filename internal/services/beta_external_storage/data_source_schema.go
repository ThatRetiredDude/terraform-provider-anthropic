// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_external_storage

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaExternalStorageDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A storage bucket in your organization's own cloud account. Anthropic writes inference data to it from each workspace it is attached to.\n\nIt needs an organization-level credential. The API returns a 404 if Anthropic has not enabled External Storage for your organization.\n\nA create registers the storage and then activates it, which is when Anthropic checks the bucket. So the bucket and Anthropic's access to it must be set up first: if the same configuration sets them up, make the storage depend on them, by reference or with `depends_on`. To use the storage, attach it to a workspace with `inference_data_privacy` on `anthropic_beta_workspace`.\n\nIf a check fails, the apply fails and shows the failed checks. The storage stays registered, as `pending_configuration`, and Terraform marks it as tainted: the next apply deletes it, registers it again and activates it. Fix what the checks name before that apply. Access to a Google Cloud Storage bucket takes 10 minutes to work after it is granted, so if the apply came sooner, wait and apply again. Leave `create_before_destroy` off, here and on every resource that refers to the storage, because Terraform passes it on: the API refuses to register a bucket twice, so the replacement would fail. `prevent_destroy` refuses the replacement too: remove it for that apply, or activate the storage with the API and run `terraform untaint`.\n\nTerraform activates storage only when it creates it. Storage that is `pending_configuration` when it is imported stays so. Activate it with the API (`POST /v1/organizations/external_storage/{external_storage_id}/activate`, with the resource's `id`), or replace it with `terraform apply -replace`.\n\nThe API refuses to delete storage that is in use. A destroy, or a change that replaces the storage, then fails with the API's message, and Terraform keeps the storage in its state. On `draining` storage a refused delete can start a removal that cannot be undone: `status.draining.removal_started` is then true, and another destroy finishes the removal.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The External Storage ID, which starts with `estrg_`. Through Claude Platform on AWS, storage whose `provider_config.type` is `aws` has its bucket ARN as its ID instead: `arn:<partition>:s3:::<bucket_name>`, where `<partition>` is the partition of the bucket's region.",
				Computed:    true,
			},
			"external_storage_id": schema.StringAttribute{
				Description: "The External Storage ID, which starts with `estrg_`. Through Claude Platform on AWS, storage whose `provider_config.type` is `aws` has its bucket ARN as its ID instead: `arn:<partition>:s3:::<bucket_name>`, where `<partition>` is the partition of the bucket's region.",
				Required:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `efs-2026-10-01` (always sent) and the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"created_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"display_name": schema.StringAttribute{
				Description: "Human-friendly display name. Null if none was set.",
				Computed:    true,
			},
			"setup_template_version": schema.StringAttribute{
				Description: "The version of Anthropic's setup template whose IAM role names this storage was found to use at activation. Null if no version was recorded, as for storage not yet activated or not on S3.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Computed:   true,
				CustomType: timetypes.RFC3339Type{},
			},
			"user_profile_id": schema.StringAttribute{
				Description: "The user profile the storage is bound to, or null.",
				Computed:    true,
			},
			"provider_config": schema.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[BetaExternalStorageProviderConfigDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"aws": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(
								path.MatchRelative().AtName("account_id"),
								path.MatchRelative().AtName("bucket_name"),
								path.MatchRelative().AtName("region"),
							),
							objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("gcp")),
						},
						CustomType: customfield.NewNestedObjectType[BetaExternalStorageProviderConfigDataSourceModelAWS](ctx),
						Attributes: map[string]schema.Attribute{
							"account_id": schema.StringAttribute{
								Description: "12-digit ID of the AWS account that owns the bucket.",
								Computed:    true,
							},
							"bucket_name": schema.StringAttribute{
								Description: "The bucket's name, without `s3://`.",
								Computed:    true,
							},
							"region": schema.StringAttribute{
								Description: "The bucket's AWS region.",
								Computed:    true,
							},
						},
					},
					"gcp": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(
								path.MatchRelative().AtName("bucket_name"),
								path.MatchRelative().AtName("project_number"),
								path.MatchRelative().AtName("region"),
							),
						},
						CustomType: customfield.NewNestedObjectType[BetaExternalStorageProviderConfigDataSourceModelGCP](ctx),
						Attributes: map[string]schema.Attribute{
							"bucket_name": schema.StringAttribute{
								Description: "The bucket's name, without `gs://`.",
								Computed:    true,
							},
							"project_number": schema.StringAttribute{
								Description: "Number of the Google Cloud project that holds the bucket.",
								Computed:    true,
							},
							"region": schema.StringAttribute{
								Description: "The bucket's Google Cloud region.",
								Computed:    true,
							},
						},
					},
				},
			},
			"status": schema.SingleNestedAttribute{
				Computed:   true,
				CustomType: customfield.NewNestedObjectType[BetaExternalStorageStatusDataSourceModel](ctx),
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
						CustomType: customfield.NewNestedObjectType[BetaExternalStorageStatusDataSourceModelPendingConfiguration](ctx),
						Attributes: map[string]schema.Attribute{},
					},
					"available": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("healthy"), path.MatchRelative().AtName("last_checked_at")),
						},
						CustomType: customfield.NewNestedObjectType[BetaExternalStorageStatusDataSourceModelAvailable](ctx),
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
						CustomType: customfield.NewNestedObjectType[BetaExternalStorageStatusDataSourceModelActive](ctx),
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
						CustomType: customfield.NewNestedObjectType[BetaExternalStorageStatusDataSourceModelDraining](ctx),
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
							},
						},
					},
				},
			},
		},
	}
}

func (d *BetaExternalStorageDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaExternalStorageDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}

// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_workspace

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/anthropics/terraform-provider-anthropic/internal/customvalidator"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaWorkspaceDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A workspace, with the arguments that are still in beta. It's the same workspace that `anthropic_workspace` manages. This type adds `inference_data_privacy`, which attaches External Storage. Manage a workspace with one of the two types, not both.\n\nTo move a workspace here from `anthropic_workspace`, add a `removed` block with `lifecycle { destroy = false }` for the old address and an `import` block for the new one. Before Terraform 1.7, run `terraform state rm` on the old address and `terraform import` on the new one. Changing only the type in the `resource` block doesn't move it. That plan fails while `deletion_protection` is on, and otherwise archives the workspace and creates another.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "ID of the Workspace.",
				Computed:    true,
			},
			"workspace_id": schema.StringAttribute{
				Description: "ID of the Workspace.",
				Required:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"archived_at": schema.StringAttribute{
				Description: "RFC 3339 datetime string indicating when the Workspace was archived, or `null` if the Workspace is not archived.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"compartment_id": schema.StringAttribute{
				Description: "Identifier for this Workspace's encryption compartment. When you configure an\nAWS KMS customer-managed encryption key (CMEK) that isn't bound to a user\nprofile, reference this value in your KMS key-policy condition so the key is\nscoped to this compartment. On GCP and Azure, Anthropic enforces the compartment\nbinding automatically; you do not need to reference this value in your key\nconfiguration. See the CMEK integration guide for the required key\nconfiguration; unless your organization is on Claude Platform on AWS, it\nincludes a separate value used during key validation. On Claude Platform on AWS\nthere is no separate validation value: your organization's own key is validated\nagainst this Workspace's own value when it is attached, so if its key policy\nuses the compartment condition, add this value to it before attaching the key.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "RFC 3339 datetime string indicating when the Workspace was created.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"display_color": schema.StringAttribute{
				Description: "Hex color code representing the Workspace in the Anthropic Console.",
				Computed:    true,
			},
			"external_key_id": schema.StringAttribute{
				Description: "ID of the customer-managed encryption key (CMEK) configuration to use for this\nWorkspace. Setting this field requires CMEK to be enabled for your\norganization. When set, data stored for this Workspace is encrypted with the\nreferenced key. Create key configurations with the External Keys API. On\nClaude Platform on AWS the value for an AWS KMS key is the key's ARN, and your\norganization's own key must be a single-Region key in the same Region as the\nWorkspace. If that key is outside the Workspace's AWS account, it can be attached\nonly by updating an active Workspace. On that platform the key is validated\nagainst this Workspace when it is attached, so a key-policy problem is reported\nas an error on this request. This field is write-once: once a key is attached to\na Workspace it cannot be detached or replaced. To rotate key material, rotate\nthe underlying key on your cloud KMS; the `external_key_id` stays the same.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "Name of the Workspace.",
				Computed:    true,
			},
			"user_profile_id": schema.StringAttribute{
				Description: "ID of the user profile attached to the Workspace, or null if it has none. Every inference request through a Workspace that has a user profile must name that profile.",
				Computed:    true,
			},
			"tags": schema.MapAttribute{
				Description: "User-defined tags as string key-value pairs. Keys may not begin with `anthropic`.",
				Computed:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"data_residency": schema.SingleNestedAttribute{
				Description: "Data residency configuration.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaWorkspaceDataResidencyDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"allowed_inference_geos": schema.ListAttribute{
						Description: "Permitted inference geo values. 'unrestricted' means all geos are allowed.\nHere the API value \"unrestricted\" is the one-element list `[\"unrestricted\"]`.",
						Computed:    true,
						Validators: []validator.List{
							listvalidator.ValueStringsAre(
								stringvalidator.OneOfCaseInsensitive(
									"global",
									"us",
									"unrestricted",
								),
							),
							customvalidator.SoleElement("unrestricted"),
						},
						CustomType:  customfield.NewListType[types.String](ctx),
						ElementType: types.StringType,
					},
					"default_inference_geo": schema.StringAttribute{
						Description: "Default inference geo applied when requests omit the parameter.\nAvailable values: \"global\", \"us\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("global", "us"),
						},
					},
					"workspace_geo": schema.StringAttribute{
						Description: "Geographic region for workspace data storage. Immutable after creation.\nAvailable values: \"us\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("us"),
						},
					},
				},
			},
			"inference_data_privacy": schema.SingleNestedAttribute{
				Description: "Where the Workspace's retained inference data and transcript copies go, and whether Anthropic's human review applies. Terraform reads this attribute only if you put `efs-2026-10-01` in `betas`. The attribute includes `safeguards_storage` even if your organization doesn't have External Storage enabled. Each of the other nested attributes has a value only if the corresponding feature is enabled.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacyDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"human_review": schema.SingleNestedAttribute{
						Description: "The Workspace's human review setting. Human review is off only while this is `disabled` and Anthropic's approval stands.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacyHumanReviewDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"type": schema.StringAttribute{
								Description: `Available values: "disabled", "enabled".`,
								Computed:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("disabled", "enabled"),
								},
							},
						},
					},
					"safeguards_storage": schema.SingleNestedAttribute{
						Description: "Where the data Anthropic's safeguards systems retain for the Workspace goes. `external` sends it to the External Storage that `external_storage_id` names. `internal` means no External Storage: it goes to Anthropic's storage or, on a cloud provider's platform, to that provider's storage. `none` means that the organization's zero data retention applies, even if External Storage is still attached. A recent change may not have taken effect yet.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"internal": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("external"), path.MatchRelative().AtParent().AtName("none")),
								},
								CustomType: customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModelInternal](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"external": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("external_storage_id")),
								},
								CustomType: customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModelExternal](ctx),
								Attributes: map[string]schema.Attribute{
									"external_storage_id": schema.StringAttribute{
										Description: "The External Storage ID, which starts with `estrg_`. Through Claude Platform on AWS, storage whose `provider_config.type` is `aws` has its bucket ARN as its ID instead: `arn:<partition>:s3:::<bucket_name>`, where `<partition>` is the partition of the bucket's region.",
										Computed:    true,
									},
								},
							},
							"none": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacySafeguardsStorageDataSourceModelNone](ctx),
								Attributes: map[string]schema.Attribute{},
							},
						},
					},
					"transcripts_storage": schema.SingleNestedAttribute{
						Description: "Where copies of the Workspace's transcripts and its cases (Anthropic's safety findings about those transcripts) go. `external` sends them to the External Storage that `external_storage_id` names. `internal` means no External Storage, so no copies are made. A recent change may not have taken effect yet.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"internal": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("external"), path.MatchRelative().AtParent().AtName("none")),
								},
								CustomType: customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModelInternal](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"external": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("external_storage_id")),
								},
								CustomType: customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModelExternal](ctx),
								Attributes: map[string]schema.Attribute{
									"external_storage_id": schema.StringAttribute{
										Description: "The External Storage ID, which starts with `estrg_`. Through Claude Platform on AWS, storage whose `provider_config.type` is `aws` has its bucket ARN as its ID instead: `arn:<partition>:s3:::<bucket_name>`, where `<partition>` is the partition of the bucket's region.",
										Computed:    true,
									},
								},
							},
							"none": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacyTranscriptsStorageDataSourceModelNone](ctx),
								Attributes: map[string]schema.Attribute{},
							},
						},
					},
				},
			},
		},
	}
}

func (d *BetaWorkspaceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaWorkspaceDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}

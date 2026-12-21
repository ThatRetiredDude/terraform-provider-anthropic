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
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*BetaWorkspaceResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A workspace, with the arguments that are still in beta. It's the same workspace that `anthropic_workspace` manages. This type adds `inference_data_privacy`, which attaches External Storage. Manage a workspace with one of the two types, not both.\n\nTo move a workspace here from `anthropic_workspace`, add a `removed` block with `lifecycle { destroy = false }` for the old address and an `import` block for the new one. Before Terraform 1.7, run `terraform state rm` on the old address and `terraform import` on the new one. Changing only the type in the `resource` block doesn't move it. That plan fails while `deletion_protection` is on, and otherwise archives the workspace and creates another.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:   "ID of the Workspace.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Description: "Name of the Workspace.",
				Required:    true,
			},
			"tags": schema.MapAttribute{
				Description: "User-defined tags as string key-value pairs. Keys may not begin with `anthropic`.",
				Optional:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"display_color": schema.StringAttribute{
				Description:   "Hex color code representing the Workspace in the Anthropic Console.",
				Computed:      true,
				Optional:      true,
				CustomType:    customfield.CaseInsensitiveStringType{},
				PlanModifiers: []planmodifier.String{customfield.KeepNormalizedString[customfield.LowercaseNormalizer](), stringplanmodifier.UseStateForUnknown()},
			},
			"external_key_id": schema.StringAttribute{
				Description:   "ID of the customer-managed encryption key (CMEK) configuration to use for this\nWorkspace. Setting this field requires CMEK to be enabled for your\norganization. When set, data stored for this Workspace is encrypted with the\nreferenced key. Create key configurations with the External Keys API. On\nClaude Platform on AWS the value for an AWS KMS key is the key's ARN, and your\norganization's own key must be a single-Region key in the same Region as the\nWorkspace. If that key is outside the Workspace's AWS account, it can be attached\nonly by updating an active Workspace. On that platform the key is validated\nagainst this Workspace when it is attached, so a key-policy problem is reported\nas an error on this request. This field is write-once: once a key is attached to\na Workspace it cannot be detached or replaced. To rotate key material, rotate\nthe underlying key on your cloud KMS; the `external_key_id` stays the same.\n\nTo use a different value, create a new workspace, as another `anthropic_beta_workspace` resource, and move over to it. A value that is not known until apply, such as the `id` of a resource that the same plan creates, passes the plan. If it turns out to be different, the apply fails and the workspace stays as it is.\n\nA workspace and its key must have the same user profile, or both have none.\nThis value cannot be changed once it is set: a plan that changes it fails.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), customfield.FixedOnceSet()},
			},
			"user_profile_id": schema.StringAttribute{
				Description:   "ID of a user profile to attach to the Workspace. Every inference request through the Workspace must then name this user profile; the API rejects a request that names none or a different one. The user profile can't be replaced or removed later, and it can't be deleted until every Workspace that has it is archived.\n\nTo use a different value, create a new workspace, as another `anthropic_beta_workspace` resource, and move over to it. A value that is not known until apply, such as the `id` of a resource that the same plan creates, passes the plan. If it turns out to be different, the apply fails and the workspace stays as it is.\n\nA workspace and its key must have the same user profile, or both have none.\nThis value cannot be changed once it is set: a plan that changes it fails.",
				Computed:      true,
				Optional:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), customfield.FixedOnceSet()},
			},
			"data_residency": schema.SingleNestedAttribute{
				Description: "Data residency configuration for the workspace. If omitted, defaults to `workspace_geo: \"us\"`, `allowed_inference_geos: \"unrestricted\"`, and `default_inference_geo: \"global\"`.\nRemoving it from the configuration keeps the current value.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[BetaWorkspaceDataResidencyModel](ctx),
				Attributes: map[string]schema.Attribute{
					"allowed_inference_geos": schema.ListAttribute{
						Description: "Permitted inference geo values. Defaults to 'unrestricted' if omitted, which allows all geos. Use the string 'unrestricted' to allow all geos, or a list of specific geos.\nHere the API value \"unrestricted\" is the one-element list `[\"unrestricted\"]`.\nRemoving it from the configuration keeps the current value.",
						Computed:    true,
						Optional:    true,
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
						Description: "Default inference geo applied when requests omit the parameter. Defaults to 'global' if omitted. Must be a member of `allowed_inference_geos` unless `allowed_inference_geos` is `\"unrestricted\"`.\nAvailable values: \"global\", \"us\".\nRemoving it from the configuration keeps the current value.",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("global", "us"),
						},
					},
					"workspace_geo": schema.StringAttribute{
						Description: "Geographic region for workspace data storage. Immutable after creation. Defaults to 'us' if omitted.\nAvailable values: \"us\".\nThis value can only be set when the resource is created: a plan that changes it fails.",
						Computed:    true,
						Optional:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("us"),
						},
						PlanModifiers: []planmodifier.String{stringplanmodifier.UseNonNullStateForUnknown(), customfield.FixedOnceSet()},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"inference_data_privacy": schema.SingleNestedAttribute{
				Description: "Where the Workspace's retained inference data and transcript copies go, and whether Anthropic's human review applies.\n\nTo use this argument, put `efs-2026-10-01` in `betas`. Without it, an apply that sets this argument fails, and Terraform reads no value for it.\n\nAnthropic must have enabled your organization for External Storage before you set `transcripts_storage` or an `external` `safeguards_storage`, and for human review control before you set `human_review`. Otherwise the apply fails with a 400.\n\nTo set this field, use an OAuth token or an API key that belongs to a user or a service account. An Admin API key can only set `safeguards_storage` to `none`, and only if the organization is on zero data retention and the change doesn't detach storage.\n\nTo attach External Storage, write `safeguards_storage = { external = { external_storage_id = \"estrg_...\" } }`. `transcripts_storage` takes the same form, and you can set either alone. To detach, set the member to `{ internal = {} }`. With zero data retention, set `safeguards_storage` to `{ none = {} }` instead. An attach or a detach takes effect some time after the apply.\n\nTerraform manages only the members that you set. If you take a member or the whole block out of the configuration, the workspace keeps the values it has, and Terraform plans no change.",
				Computed:    true,
				Optional:    true,
				CustomType:  customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacyModel](ctx),
				Attributes: map[string]schema.Attribute{
					"human_review": schema.SingleNestedAttribute{
						Description: "Whether Anthropic's human review applies to the Workspace. `disabled` needs Anthropic's approval. If you leave this argument out, a new workspace gets `enabled` and an existing workspace keeps the value it has.",
						Computed:    true,
						Optional:    true,
						CustomType:  customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacyHumanReviewModel](ctx),
						Attributes: map[string]schema.Attribute{
							"type": schema.StringAttribute{
								Description: `Available values: "disabled", "enabled".`,
								Computed:    true,
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.OneOfCaseInsensitive("disabled", "enabled"),
								},
							},
						},
					},
					"safeguards_storage": schema.SingleNestedAttribute{
						Description: "Where the data Anthropic's safeguards systems retain for the Workspace goes. `external` sends it, once the attach takes effect, to the External Storage that `external_storage_id` names. `internal` means no External Storage: it goes to Anthropic's storage or, on a cloud provider's platform, to that provider's storage. Organizations with zero data retention must use the Console to change to `internal`. For these organizations, `none` turns retention off and detaches this field's External Storage, while changing to `external` turns retention on. If an existing Workspace can't change to `external`, create a new one with that storage. If you leave this argument out, a new workspace gets `internal` (`none` with zero data retention) and an existing workspace keeps the value it has.",
						Computed:    true,
						Optional:    true,
						CustomType:  customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacySafeguardsStorageModel](ctx),
						Attributes: map[string]schema.Attribute{
							"internal": schema.SingleNestedAttribute{
								Optional: true,
								Validators: []validator.Object{
									objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("external"), path.MatchRelative().AtParent().AtName("none")),
								},
								Attributes: map[string]schema.Attribute{},
							},
							"external": schema.SingleNestedAttribute{
								Optional: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("external_storage_id")),
								},
								Attributes: map[string]schema.Attribute{
									"external_storage_id": schema.StringAttribute{
										Description: "The External Storage ID, which starts with `estrg_`. Through Claude Platform on AWS, storage whose `provider_config.type` is `aws` has its bucket ARN as its ID instead: `arn:<partition>:s3:::<bucket_name>`, where `<partition>` is the partition of the bucket's region.",
										Optional:    true,
									},
								},
							},
							"none": schema.SingleNestedAttribute{
								Optional:   true,
								Attributes: map[string]schema.Attribute{},
							},
						},
					},
					"transcripts_storage": schema.SingleNestedAttribute{
						Description: "Where copies of the Workspace's transcripts and its cases (Anthropic's safety findings about those transcripts) go. `external` sends them, once the attach takes effect, to the External Storage that `external_storage_id` names. `internal` means no External Storage, so no copies are made. If you leave this argument out, a new workspace gets `internal` and an existing workspace keeps the value it has.",
						Computed:    true,
						Optional:    true,
						CustomType:  customfield.NewNestedObjectType[BetaWorkspaceInferenceDataPrivacyTranscriptsStorageModel](ctx),
						Attributes: map[string]schema.Attribute{
							"internal": schema.SingleNestedAttribute{
								Optional: true,
								Validators: []validator.Object{
									objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("external"), path.MatchRelative().AtParent().AtName("none")),
								},
								Attributes: map[string]schema.Attribute{},
							},
							"external": schema.SingleNestedAttribute{
								Optional: true,
								Validators: []validator.Object{
									objectvalidator.AlsoRequires(path.MatchRelative().AtName("external_storage_id")),
								},
								Attributes: map[string]schema.Attribute{
									"external_storage_id": schema.StringAttribute{
										Description: "The External Storage ID, which starts with `estrg_`. Through Claude Platform on AWS, storage whose `provider_config.type` is `aws` has its bucket ARN as its ID instead: `arn:<partition>:s3:::<bucket_name>`, where `<partition>` is the partition of the bucket's region.",
										Optional:    true,
									},
								},
							},
							"none": schema.SingleNestedAttribute{
								Optional:   true,
								Attributes: map[string]schema.Attribute{},
							},
						},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to the provider's `betas`. Changing only this list updates the resource in place. If the API stops accepting a value, correct the list and run `terraform apply -refresh=false`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"deletion_protection": protection.Attribute(),
			"archived_at": schema.StringAttribute{
				Description:   "RFC 3339 datetime string indicating when the Workspace was archived, or `null` if the Workspace is not archived.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"compartment_id": schema.StringAttribute{
				Description:   "Identifier for this Workspace's encryption compartment. When you configure an\nAWS KMS customer-managed encryption key (CMEK) that isn't bound to a user\nprofile, reference this value in your KMS key-policy condition so the key is\nscoped to this compartment. On GCP and Azure, Anthropic enforces the compartment\nbinding automatically; you do not need to reference this value in your key\nconfiguration. See the CMEK integration guide for the required key\nconfiguration; unless your organization is on Claude Platform on AWS, it\nincludes a separate value used during key validation. On Claude Platform on AWS\nthere is no separate validation value: your organization's own key is validated\nagainst this Workspace's own value when it is attached, so if its key policy\nuses the compartment condition, add this value to it before attaching the key.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Description:   "RFC 3339 datetime string indicating when the Workspace was created.",
				Computed:      true,
				CustomType:    timetypes.RFC3339Type{},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *BetaWorkspaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (r *BetaWorkspaceResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{}
}

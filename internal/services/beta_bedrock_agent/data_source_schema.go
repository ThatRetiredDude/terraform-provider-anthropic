// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_agent

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigValidators = (*BetaBedrockAgentDataSource)(nil)

func DataSourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "A Managed Agents `agent` on Amazon Bedrock.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Unique identifier of the agent to retrieve.",
				Computed:    true,
			},
			"agent_id": schema.StringAttribute{
				Description: "Unique identifier of the agent to retrieve.",
				Required:    true,
			},
			"version": schema.Int64Attribute{
				Description: "Agent version. Omit for the most recent version. Must be at least 1 if specified.",
				Computed:    true,
				Optional:    true,
			},
			"betas": schema.ListAttribute{
				Description: "Values to send in the `anthropic-beta` header, in addition to `managed-agents-2026-04-01` (always sent) and the provider's `betas`.",
				Optional:    true,
				CustomType:  customfield.NewListType[types.String](ctx),
				ElementType: types.StringType,
			},
			"archived_at": schema.StringAttribute{
				Description: "When the agent was archived. Null if not archived.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"created_at": schema.StringAttribute{
				Description: "When version 1 was created. The same on every version.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"description": schema.StringAttribute{
				Description: "Description of what the agent does. Null until set.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "Human-readable name of the agent.",
				Computed:    true,
			},
			"resource_arn": schema.StringAttribute{
				Description: "ARN of the agent itself, not of an IAM role. It never changes. Null for an agent that was created without one.",
				Computed:    true,
			},
			"system": schema.StringAttribute{
				Description: "System prompt. Null until set.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "When this version was written.",
				Computed:    true,
				CustomType:  timetypes.RFC3339Type{},
			},
			"metadata": schema.MapAttribute{
				Description: "Arbitrary key-value metadata.",
				Computed:    true,
				CustomType:  customfield.NewMapType[types.String](ctx),
				ElementType: types.StringType,
			},
			"created_by": schema.SingleNestedAttribute{
				Description: "The caller that created the agent. The same on every version. Null when no creator was recorded.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentCreatedByDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"person_actor": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("issuer"), path.MatchRelative().AtName("subject")),
							objectvalidator.ExactlyOneOf(
								path.MatchRelative().AtParent().AtName("role_actor"),
								path.MatchRelative().AtParent().AtName("iam_user_actor"),
								path.MatchRelative().AtParent().AtName("root_user_actor"),
							),
						},
						CustomType: customfield.NewNestedObjectType[BetaBedrockAgentCreatedByDataSourceModelPersonActor](ctx),
						Attributes: map[string]schema.Attribute{
							"issuer": schema.StringAttribute{
								Description: "The person's identity provider.",
								Computed:    true,
							},
							"subject": schema.StringAttribute{
								Description: "The person's subject at that identity provider.",
								Computed:    true,
							},
						},
					},
					"role_actor": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("arn"), path.MatchRelative().AtName("role_id")),
						},
						CustomType: customfield.NewNestedObjectType[BetaBedrockAgentCreatedByDataSourceModelRoleActor](ctx),
						Attributes: map[string]schema.Attribute{
							"arn": schema.StringAttribute{
								Description: "The IAM role's ARN.",
								Computed:    true,
							},
							"role_id": schema.StringAttribute{
								Description: "The IAM role's unique ID.",
								Computed:    true,
							},
						},
					},
					"iam_user_actor": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("arn"), path.MatchRelative().AtName("iam_user_id")),
						},
						CustomType: customfield.NewNestedObjectType[BetaBedrockAgentCreatedByDataSourceModelIAMUserActor](ctx),
						Attributes: map[string]schema.Attribute{
							"arn": schema.StringAttribute{
								Description: "The IAM user's ARN at the time of the request. Renaming the user changes its ARN and not its ID.",
								Computed:    true,
							},
							"iam_user_id": schema.StringAttribute{
								Description: "The IAM user's unique ID.",
								Computed:    true,
							},
						},
					},
					"root_user_actor": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("arn")),
						},
						CustomType: customfield.NewNestedObjectType[BetaBedrockAgentCreatedByDataSourceModelRootUserActor](ctx),
						Attributes: map[string]schema.Attribute{
							"arn": schema.StringAttribute{
								Description: "The root user's ARN.",
								Computed:    true,
							},
						},
					},
				},
			},
			"execution_identity": schema.SingleNestedAttribute{
				Description: "The IAM role that a session of this agent can take when its create-session request names no role (see the text of `execution_identity` on create session), as an object: `{\"type\": \"aws_role\", \"role_arn\": \"<role ARN>\"}`. This field does not limit the roles of the agent's sessions: a create-session request can name another role. It is not the execution role of the session's sandbox. This field is null only for an agent that was stored with no role, which no request can create.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentExecutionIdentityDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"aws_role": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("role_arn")),
						},
						CustomType: customfield.NewNestedObjectType[BetaBedrockAgentExecutionIdentityDataSourceModelAWSRole](ctx),
						Attributes: map[string]schema.Attribute{
							"role_arn": schema.StringAttribute{
								Description: "The IAM role's ARN.",
								Computed:    true,
							},
						},
					},
				},
			},
			"mcp_servers": schema.ListNestedAttribute{
				Description: "MCP servers the agent connects to.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentMCPServersDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"aws_agentcore_gateway": schema.SingleNestedAttribute{
							Computed: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("gateway_arn"), path.MatchRelative().AtName("name")),
							},
							CustomType: customfield.NewNestedObjectType[BetaBedrockAgentMCPServersDataSourceModelAWSAgentcoreGateway](ctx),
							Attributes: map[string]schema.Attribute{
								"gateway_arn": schema.StringAttribute{
									Description: "ARN of the gateway.",
									Computed:    true,
								},
								"name": schema.StringAttribute{
									Description: "Unique name of this server, referenced by mcp_toolset configurations.",
									Computed:    true,
								},
							},
						},
					},
					Validators: []validator.Object{},
				},
			},
			"model": schema.SingleNestedAttribute{
				Description: "Model the agent uses.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentModelDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"id": schema.StringAttribute{
						Description: "The model that will power your agent.\n\nSee [models](https://docs.anthropic.com/en/docs/models-overview) for additional details and options.",
						Computed:    true,
					},
					"effort": schema.SingleNestedAttribute{
						Description: "How hard Claude works on each inference call. One of `low`, `medium`, `high`, `xhigh`, `max`. Always present; resolved to the per-model default at save time when not supplied.",
						Computed:    true,
						CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentModelEffortDataSourceModel](ctx),
						Attributes: map[string]schema.Attribute{
							"low": schema.SingleNestedAttribute{
								Computed: true,
								Validators: []validator.Object{
									objectvalidator.ExactlyOneOf(
										path.MatchRelative().AtParent().AtName("medium"),
										path.MatchRelative().AtParent().AtName("high"),
										path.MatchRelative().AtParent().AtName("xhigh"),
										path.MatchRelative().AtParent().AtName("max"),
									),
								},
								CustomType: customfield.NewNestedObjectType[BetaBedrockAgentModelEffortDataSourceModelLow](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"medium": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaBedrockAgentModelEffortDataSourceModelMedium](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"high": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaBedrockAgentModelEffortDataSourceModelHigh](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"xhigh": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaBedrockAgentModelEffortDataSourceModelXhigh](ctx),
								Attributes: map[string]schema.Attribute{},
							},
							"max": schema.SingleNestedAttribute{
								Computed:   true,
								CustomType: customfield.NewNestedObjectType[BetaBedrockAgentModelEffortDataSourceModelMax](ctx),
								Attributes: map[string]schema.Attribute{},
							},
						},
					},
					"inference_geo": schema.StringAttribute{
						Description: "Geographic region for model inference. When unset, requests fall through to the workspace's default_inference_geo.",
						Computed:    true,
					},
					"speed": schema.StringAttribute{
						Description: "Inference speed mode. `fast` provides significantly faster output token generation at premium pricing. Defaults to `standard`. Not all models support `fast`; invalid combinations are rejected at create time.\nAvailable values: \"standard\", \"fast\".",
						Computed:    true,
						Validators: []validator.String{
							stringvalidator.OneOfCaseInsensitive("standard", "fast"),
						},
					},
				},
			},
			"multiagent": schema.SingleNestedAttribute{
				Description: "Multiagent orchestration configuration. Null when the agent is single-threaded.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentMultiagentDataSourceModel](ctx),
				Attributes: map[string]schema.Attribute{
					"coordinator": schema.SingleNestedAttribute{
						Computed: true,
						Validators: []validator.Object{
							objectvalidator.AlsoRequires(path.MatchRelative().AtName("agents")),
						},
						CustomType: customfield.NewNestedObjectType[BetaBedrockAgentMultiagentDataSourceModelCoordinator](ctx),
						Attributes: map[string]schema.Attribute{
							"agents": schema.ListNestedAttribute{
								Description: "Agents the coordinator may spawn as session threads, each resolved to a specific version.",
								Computed:    true,
								CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentMultiagentCoordinatorAgentsDataSourceModel](ctx),
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"agent": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.AlsoRequires(path.MatchRelative().AtName("id"), path.MatchRelative().AtName("version")),
											},
											CustomType: customfield.NewNestedObjectType[BetaBedrockAgentMultiagentCoordinatorAgentsDataSourceModelAgent](ctx),
											Attributes: map[string]schema.Attribute{
												"id": schema.StringAttribute{
													Computed: true,
												},
												"version": schema.Int64Attribute{
													Computed: true,
												},
											},
										},
									},
									Validators: []validator.Object{},
								},
							},
						},
					},
				},
			},
			"skills": schema.ListNestedAttribute{
				Description: "Folders of skills available to the agent.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentSkillsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"sandbox_path": schema.SingleNestedAttribute{
							Computed: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("path")),
								objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("s3_mount")),
							},
							CustomType: customfield.NewNestedObjectType[BetaBedrockAgentSkillsDataSourceModelSandboxPath](ctx),
							Attributes: map[string]schema.Attribute{
								"path": schema.StringAttribute{
									Description: "Absolute path of the folder.",
									Computed:    true,
								},
							},
						},
						"s3_mount": schema.SingleNestedAttribute{
							Computed: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(
									path.MatchRelative().AtName("mount_path"),
									path.MatchRelative().AtName("region"),
									path.MatchRelative().AtName("s3_uri"),
								),
							},
							CustomType: customfield.NewNestedObjectType[BetaBedrockAgentSkillsDataSourceModelS3Mount](ctx),
							Attributes: map[string]schema.Attribute{
								"mount_path": schema.StringAttribute{
									Description: "Where the folder is mounted in the sandbox.",
									Computed:    true,
								},
								"region": schema.StringAttribute{
									Description: "AWS Region of the bucket.",
									Computed:    true,
								},
								"s3_uri": schema.StringAttribute{
									Description: "The S3 folder, with exactly one trailing `/`. `{session_id}` is returned as written.",
									Computed:    true,
									CustomType:  customfield.URLStringType{},
								},
							},
						},
					},
					Validators: []validator.Object{},
				},
			},
			"tools": schema.ListNestedAttribute{
				Description: "Tool configurations available to the agent, with every default filled in.",
				Computed:    true,
				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsDataSourceModel](ctx),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"agent_toolset_20260401": schema.SingleNestedAttribute{
							Computed: true,
							Validators: []validator.Object{
								objectvalidator.ExactlyOneOf(
									path.MatchRelative().AtParent().AtName("mcp_toolset"),
									path.MatchRelative().AtParent().AtName("custom"),
									path.MatchRelative().AtParent().AtName("memory_toolset_20261030"),
								),
							},
							CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsDataSourceModelAgentToolset20260401](ctx),
							Attributes: map[string]schema.Attribute{
								"configs": schema.ListNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectListType[BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"bash": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
													objectvalidator.ExactlyOneOf(
														path.MatchRelative().AtParent().AtName("edit"),
														path.MatchRelative().AtParent().AtName("read"),
														path.MatchRelative().AtParent().AtName("write"),
														path.MatchRelative().AtParent().AtName("glob"),
														path.MatchRelative().AtParent().AtName("grep"),
														path.MatchRelative().AtParent().AtName("web_fetch"),
														path.MatchRelative().AtParent().AtName("web_search"),
													),
												},
												CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelBash](ctx),
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Computed: true,
													},
													"permission_policy": schema.SingleNestedAttribute{
														Description: "Permission policy for tool execution.",
														Computed:    true,
														CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel](ctx),
														Attributes: map[string]schema.Attribute{
															"always_allow": schema.SingleNestedAttribute{
																Computed: true,
																Validators: []validator.Object{
																	objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
																},
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAllow](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"always_ask": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAsk](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"auto": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAuto](ctx),
																Attributes: map[string]schema.Attribute{},
															},
														},
													},
												},
											},
											"edit": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
												},
												CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelEdit](ctx),
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Computed: true,
													},
													"permission_policy": schema.SingleNestedAttribute{
														Description: "Permission policy for tool execution.",
														Computed:    true,
														CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel](ctx),
														Attributes: map[string]schema.Attribute{
															"always_allow": schema.SingleNestedAttribute{
																Computed: true,
																Validators: []validator.Object{
																	objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
																},
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAllow](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"always_ask": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAsk](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"auto": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAuto](ctx),
																Attributes: map[string]schema.Attribute{},
															},
														},
													},
												},
											},
											"read": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
												},
												CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelRead](ctx),
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Computed: true,
													},
													"permission_policy": schema.SingleNestedAttribute{
														Description: "Permission policy for tool execution.",
														Computed:    true,
														CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel](ctx),
														Attributes: map[string]schema.Attribute{
															"always_allow": schema.SingleNestedAttribute{
																Computed: true,
																Validators: []validator.Object{
																	objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
																},
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAllow](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"always_ask": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAsk](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"auto": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAuto](ctx),
																Attributes: map[string]schema.Attribute{},
															},
														},
													},
												},
											},
											"write": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
												},
												CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelWrite](ctx),
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Computed: true,
													},
													"permission_policy": schema.SingleNestedAttribute{
														Description: "Permission policy for tool execution.",
														Computed:    true,
														CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel](ctx),
														Attributes: map[string]schema.Attribute{
															"always_allow": schema.SingleNestedAttribute{
																Computed: true,
																Validators: []validator.Object{
																	objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
																},
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAllow](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"always_ask": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAsk](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"auto": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAuto](ctx),
																Attributes: map[string]schema.Attribute{},
															},
														},
													},
												},
											},
											"glob": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
												},
												CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelGlob](ctx),
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Computed: true,
													},
													"permission_policy": schema.SingleNestedAttribute{
														Description: "Permission policy for tool execution.",
														Computed:    true,
														CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel](ctx),
														Attributes: map[string]schema.Attribute{
															"always_allow": schema.SingleNestedAttribute{
																Computed: true,
																Validators: []validator.Object{
																	objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
																},
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAllow](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"always_ask": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAsk](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"auto": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAuto](ctx),
																Attributes: map[string]schema.Attribute{},
															},
														},
													},
												},
											},
											"grep": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
												},
												CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelGrep](ctx),
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Computed: true,
													},
													"permission_policy": schema.SingleNestedAttribute{
														Description: "Permission policy for tool execution.",
														Computed:    true,
														CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel](ctx),
														Attributes: map[string]schema.Attribute{
															"always_allow": schema.SingleNestedAttribute{
																Computed: true,
																Validators: []validator.Object{
																	objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
																},
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAllow](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"always_ask": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAsk](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"auto": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAuto](ctx),
																Attributes: map[string]schema.Attribute{},
															},
														},
													},
												},
											},
											"web_fetch": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
												},
												CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelWebFetch](ctx),
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Computed: true,
													},
													"permission_policy": schema.SingleNestedAttribute{
														Description: "Permission policy for tool execution.",
														Computed:    true,
														CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel](ctx),
														Attributes: map[string]schema.Attribute{
															"always_allow": schema.SingleNestedAttribute{
																Computed: true,
																Validators: []validator.Object{
																	objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
																},
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAllow](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"always_ask": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAsk](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"auto": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAuto](ctx),
																Attributes: map[string]schema.Attribute{},
															},
														},
													},
													"url_sources": schema.SingleNestedAttribute{
														Description: "Which sources contribute URLs the tool may fetch, always in the object form. Null when not set, which allows every source.",
														Computed:    true,
														CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesDataSourceModel](ctx),
														Attributes: map[string]schema.Attribute{
															"client_tool_results": schema.SingleNestedAttribute{
																Description: "Which custom tools' results contribute URLs that may be fetched. Null when not set, which allows every custom tool's results.",
																Computed:    true,
																CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel](ctx),
																Attributes: map[string]schema.Attribute{
																	"all": schema.SingleNestedAttribute{
																		Computed: true,
																		Validators: []validator.Object{
																			objectvalidator.ExactlyOneOf(
																				path.MatchRelative().AtParent().AtName("none"),
																				path.MatchRelative().AtParent().AtName("only"),
																				path.MatchRelative().AtParent().AtName("except"),
																			),
																		},
																		CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll](ctx),
																		Attributes: map[string]schema.Attribute{},
																	},
																	"none": schema.SingleNestedAttribute{
																		Computed:   true,
																		CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone](ctx),
																		Attributes: map[string]schema.Attribute{},
																	},
																	"only": schema.SingleNestedAttribute{
																		Computed: true,
																		Validators: []validator.Object{
																			objectvalidator.AlsoRequires(path.MatchRelative().AtName("tools")),
																		},
																		CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly](ctx),
																		Attributes: map[string]schema.Attribute{
																			"tools": schema.ListNestedAttribute{
																				Description: `The tools whose results contribute. Between 1 and 128 entries, each with a different name. An empty list is rejected; use "none" to allow no tool's results.`,
																				Computed:    true,
																				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsDataSourceModel](ctx),
																				NestedObject: schema.NestedAttributeObject{
																					Attributes: map[string]schema.Attribute{
																						"name": schema.StringAttribute{
																							Description: "Name of the tool. Compared exactly, so upper and lower case letters are different.",
																							Computed:    true,
																						},
																					},
																				},
																			},
																		},
																	},
																	"except": schema.SingleNestedAttribute{
																		Computed: true,
																		Validators: []validator.Object{
																			objectvalidator.AlsoRequires(path.MatchRelative().AtName("tools")),
																		},
																		CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept](ctx),
																		Attributes: map[string]schema.Attribute{
																			"tools": schema.ListNestedAttribute{
																				Description: `The tools whose results do not contribute. Between 1 and 128 entries, each with a different name. An empty list is rejected; use "all" to leave out no tool's results.`,
																				Computed:    true,
																				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsDataSourceModel](ctx),
																				NestedObject: schema.NestedAttributeObject{
																					Attributes: map[string]schema.Attribute{
																						"name": schema.StringAttribute{
																							Description: "Name of the tool. Compared exactly, so upper and lower case letters are different.",
																							Computed:    true,
																						},
																					},
																				},
																			},
																		},
																	},
																},
															},
															"server_tool_results": schema.SingleNestedAttribute{
																Description: "Which of the web_search and web_fetch tools' results contribute URLs that may be fetched. Null when not set, which allows both.",
																Computed:    true,
																CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel](ctx),
																Attributes: map[string]schema.Attribute{
																	"all": schema.SingleNestedAttribute{
																		Computed: true,
																		Validators: []validator.Object{
																			objectvalidator.ExactlyOneOf(
																				path.MatchRelative().AtParent().AtName("none"),
																				path.MatchRelative().AtParent().AtName("only"),
																				path.MatchRelative().AtParent().AtName("except"),
																			),
																		},
																		CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll](ctx),
																		Attributes: map[string]schema.Attribute{},
																	},
																	"none": schema.SingleNestedAttribute{
																		Computed:   true,
																		CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone](ctx),
																		Attributes: map[string]schema.Attribute{},
																	},
																	"only": schema.SingleNestedAttribute{
																		Computed: true,
																		Validators: []validator.Object{
																			objectvalidator.AlsoRequires(path.MatchRelative().AtName("tools")),
																		},
																		CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly](ctx),
																		Attributes: map[string]schema.Attribute{
																			"tools": schema.ListNestedAttribute{
																				Description: `The tools whose results contribute. Between 1 and 128 entries, each with a different name. An empty list is rejected; use "none" to allow no tool's results.`,
																				Computed:    true,
																				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsDataSourceModel](ctx),
																				NestedObject: schema.NestedAttributeObject{
																					Attributes: map[string]schema.Attribute{
																						"name": schema.StringAttribute{
																							Description: "Name of the tool. Compared exactly, so upper and lower case letters are different.",
																							Computed:    true,
																						},
																					},
																				},
																			},
																		},
																	},
																	"except": schema.SingleNestedAttribute{
																		Computed: true,
																		Validators: []validator.Object{
																			objectvalidator.AlsoRequires(path.MatchRelative().AtName("tools")),
																		},
																		CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept](ctx),
																		Attributes: map[string]schema.Attribute{
																			"tools": schema.ListNestedAttribute{
																				Description: `The tools whose results do not contribute. Between 1 and 128 entries, each with a different name. An empty list is rejected; use "all" to leave out no tool's results.`,
																				Computed:    true,
																				CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsDataSourceModel](ctx),
																				NestedObject: schema.NestedAttributeObject{
																					Attributes: map[string]schema.Attribute{
																						"name": schema.StringAttribute{
																							Description: "Name of the tool. Compared exactly, so upper and lower case letters are different.",
																							Computed:    true,
																						},
																					},
																				},
																			},
																		},
																	},
																},
															},
															"user_input": schema.SingleNestedAttribute{
																Description: "Whether URLs in the text of user messages may be fetched. Null when not set, which allows them.",
																Computed:    true,
																CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel](ctx),
																Attributes: map[string]schema.Attribute{
																	"all": schema.SingleNestedAttribute{
																		Computed: true,
																		Validators: []validator.Object{
																			objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("none")),
																		},
																		CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelAll](ctx),
																		Attributes: map[string]schema.Attribute{},
																	},
																	"none": schema.SingleNestedAttribute{
																		Computed:   true,
																		CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelNone](ctx),
																		Attributes: map[string]schema.Attribute{},
																	},
																},
															},
														},
													},
													"allowed_domains": schema.ListAttribute{
														Computed:    true,
														CustomType:  customfield.NewListType[customfield.DomainString](ctx),
														ElementType: customfield.DomainStringType{},
													},
													"blocked_domains": schema.ListAttribute{
														Computed:    true,
														CustomType:  customfield.NewListType[customfield.DomainString](ctx),
														ElementType: customfield.DomainStringType{},
													},
													"max_content_tokens": schema.Int64Attribute{
														Computed: true,
													},
												},
											},
											"web_search": schema.SingleNestedAttribute{
												Computed: true,
												Validators: []validator.Object{
													objectvalidator.AlsoRequires(path.MatchRelative().AtName("enabled"), path.MatchRelative().AtName("permission_policy")),
												},
												CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsDataSourceModelWebSearch](ctx),
												Attributes: map[string]schema.Attribute{
													"enabled": schema.BoolAttribute{
														Computed: true,
													},
													"permission_policy": schema.SingleNestedAttribute{
														Description: "Permission policy for tool execution.",
														Computed:    true,
														CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel](ctx),
														Attributes: map[string]schema.Attribute{
															"always_allow": schema.SingleNestedAttribute{
																Computed: true,
																Validators: []validator.Object{
																	objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
																},
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAllow](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"always_ask": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAsk](ctx),
																Attributes: map[string]schema.Attribute{},
															},
															"auto": schema.SingleNestedAttribute{
																Computed:   true,
																CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAuto](ctx),
																Attributes: map[string]schema.Attribute{},
															},
														},
													},
													"allowed_domains": schema.ListAttribute{
														Computed:    true,
														CustomType:  customfield.NewListType[customfield.DomainString](ctx),
														ElementType: customfield.DomainStringType{},
													},
													"blocked_domains": schema.ListAttribute{
														Computed:    true,
														CustomType:  customfield.NewListType[customfield.DomainString](ctx),
														ElementType: customfield.DomainStringType{},
													},
													"user_location": schema.SingleNestedAttribute{
														Description: "Approximate user location for search result localization.",
														Computed:    true,
														CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationDataSourceModel](ctx),
														Attributes: map[string]schema.Attribute{
															"city": schema.StringAttribute{
																Description: "City name.",
																Computed:    true,
															},
															"country": schema.StringAttribute{
																Description: "Two-letter ISO 3166-1 country code, uppercase.",
																Computed:    true,
															},
															"region": schema.StringAttribute{
																Description: "Region or state name.",
																Computed:    true,
															},
															"timezone": schema.StringAttribute{
																Description: `IANA timezone identifier, e.g. "America/Los_Angeles".`,
																Computed:    true,
															},
														},
													},
												},
											},
										},
										Validators: []validator.Object{},
									},
								},
								"default_config": schema.SingleNestedAttribute{
									Description: "Resolved default configuration for agent tools.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401DefaultConfigDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Computed: true,
										},
										"permission_policy": schema.SingleNestedAttribute{
											Description: "Permission policy for tool execution.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"always_allow": schema.SingleNestedAttribute{
													Computed: true,
													Validators: []validator.Object{
														objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
													},
													CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAllow](ctx),
													Attributes: map[string]schema.Attribute{},
												},
												"always_ask": schema.SingleNestedAttribute{
													Computed:   true,
													CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAsk](ctx),
													Attributes: map[string]schema.Attribute{},
												},
												"auto": schema.SingleNestedAttribute{
													Computed:   true,
													CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAuto](ctx),
													Attributes: map[string]schema.Attribute{},
												},
											},
										},
									},
								},
							},
						},
						"mcp_toolset": schema.SingleNestedAttribute{
							Computed: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(path.MatchRelative().AtName("mcp_server_name")),
							},
							CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsDataSourceModelMCPToolset](ctx),
							Attributes: map[string]schema.Attribute{
								"configs": schema.ListNestedAttribute{
									Computed:   true,
									CustomType: customfield.NewNestedObjectListType[BetaBedrockAgentToolsMCPToolsetConfigsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"enabled": schema.BoolAttribute{
												Computed: true,
											},
											"name": schema.StringAttribute{
												Computed: true,
											},
											"permission_policy": schema.SingleNestedAttribute{
												Description: "Permission policy for tool execution.",
												Computed:    true,
												CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModel](ctx),
												Attributes: map[string]schema.Attribute{
													"always_allow": schema.SingleNestedAttribute{
														Computed: true,
														Validators: []validator.Object{
															objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
														},
														CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAllow](ctx),
														Attributes: map[string]schema.Attribute{},
													},
													"always_ask": schema.SingleNestedAttribute{
														Computed:   true,
														CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAsk](ctx),
														Attributes: map[string]schema.Attribute{},
													},
													"auto": schema.SingleNestedAttribute{
														Computed:   true,
														CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAuto](ctx),
														Attributes: map[string]schema.Attribute{},
													},
												},
											},
										},
									},
								},
								"default_config": schema.SingleNestedAttribute{
									Description: "Resolved default configuration for all tools from an MCP server.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsMCPToolsetDefaultConfigDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Computed: true,
										},
										"permission_policy": schema.SingleNestedAttribute{
											Description: "Permission policy for tool execution.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"always_allow": schema.SingleNestedAttribute{
													Computed: true,
													Validators: []validator.Object{
														objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
													},
													CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow](ctx),
													Attributes: map[string]schema.Attribute{},
												},
												"always_ask": schema.SingleNestedAttribute{
													Computed:   true,
													CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAsk](ctx),
													Attributes: map[string]schema.Attribute{},
												},
												"auto": schema.SingleNestedAttribute{
													Computed:   true,
													CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAuto](ctx),
													Attributes: map[string]schema.Attribute{},
												},
											},
										},
									},
								},
								"mcp_server_name": schema.StringAttribute{
									Computed: true,
								},
							},
						},
						"custom": schema.SingleNestedAttribute{
							Computed: true,
							Validators: []validator.Object{
								objectvalidator.AlsoRequires(
									path.MatchRelative().AtName("description"),
									path.MatchRelative().AtName("input_schema"),
									path.MatchRelative().AtName("name"),
								),
							},
							CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsDataSourceModelCustom](ctx),
							Attributes: map[string]schema.Attribute{
								"description": schema.StringAttribute{
									Computed: true,
								},
								"input_schema": schema.StringAttribute{
									Description: "JSON Schema for custom tool input parameters.",
									Computed:    true,
									CustomType:  jsontypes.NormalizedType{},
								},
								"name": schema.StringAttribute{
									Computed: true,
								},
								"permission_policy": schema.SingleNestedAttribute{
									Description: "Permission policy for this tool. Can be absent when none was set, which means always_allow.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsCustomPermissionPolicyDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"always_allow": schema.SingleNestedAttribute{
											Computed: true,
											Validators: []validator.Object{
												objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
											},
											CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsCustomPermissionPolicyDataSourceModelAlwaysAllow](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"always_ask": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsCustomPermissionPolicyDataSourceModelAlwaysAsk](ctx),
											Attributes: map[string]schema.Attribute{},
										},
										"auto": schema.SingleNestedAttribute{
											Computed:   true,
											CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsCustomPermissionPolicyDataSourceModelAuto](ctx),
											Attributes: map[string]schema.Attribute{},
										},
									},
								},
							},
						},
						"memory_toolset_20261030": schema.SingleNestedAttribute{
							Computed:   true,
							CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsDataSourceModelMemoryToolset20261030](ctx),
							Attributes: map[string]schema.Attribute{
								"configs": schema.ListNestedAttribute{
									Description: "The entries the request sent, in its order. Empty if it sent none.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectListType[BetaBedrockAgentToolsMemoryToolset20261030ConfigsDataSourceModel](ctx),
									NestedObject: schema.NestedAttributeObject{
										Attributes: map[string]schema.Attribute{
											"enabled": schema.BoolAttribute{
												Computed: true,
											},
											"name": schema.StringAttribute{
												Description: "Memory tool identifier. `memory_list`, `memory_read` and `memory_search` read. `memory_write`, `memory_str_replace`, `memory_append` and `memory_delete` write.\nAvailable values: \"memory_list\", \"memory_read\", \"memory_search\", \"memory_write\", \"memory_str_replace\", \"memory_append\", \"memory_delete\".",
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive(
														"memory_list",
														"memory_read",
														"memory_search",
														"memory_write",
														"memory_str_replace",
														"memory_append",
														"memory_delete",
													),
												},
											},
											"permission_policy": schema.SingleNestedAttribute{
												Description: "Permission policy for tool execution.",
												Computed:    true,
												CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyDataSourceModel](ctx),
												Attributes: map[string]schema.Attribute{
													"always_allow": schema.SingleNestedAttribute{
														Computed: true,
														Validators: []validator.Object{
															objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
														},
														CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyDataSourceModelAlwaysAllow](ctx),
														Attributes: map[string]schema.Attribute{},
													},
													"always_ask": schema.SingleNestedAttribute{
														Computed:   true,
														CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyDataSourceModelAlwaysAsk](ctx),
														Attributes: map[string]schema.Attribute{},
													},
													"auto": schema.SingleNestedAttribute{
														Computed:   true,
														CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyDataSourceModelAuto](ctx),
														Attributes: map[string]schema.Attribute{},
													},
												},
											},
											"type": schema.StringAttribute{
												Description: "The same value as `name`.\nAvailable values: \"memory_list\", \"memory_read\", \"memory_search\", \"memory_write\", \"memory_str_replace\", \"memory_append\", \"memory_delete\".",
												Computed:    true,
												Validators: []validator.String{
													stringvalidator.OneOfCaseInsensitive(
														"memory_list",
														"memory_read",
														"memory_search",
														"memory_write",
														"memory_str_replace",
														"memory_append",
														"memory_delete",
													),
												},
											},
										},
									},
								},
								"default_config": schema.SingleNestedAttribute{
									Description: "Resolved default configuration for agent tools.",
									Computed:    true,
									CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigDataSourceModel](ctx),
									Attributes: map[string]schema.Attribute{
										"enabled": schema.BoolAttribute{
											Computed: true,
										},
										"permission_policy": schema.SingleNestedAttribute{
											Description: "Permission policy for tool execution.",
											Computed:    true,
											CustomType:  customfield.NewNestedObjectType[BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyDataSourceModel](ctx),
											Attributes: map[string]schema.Attribute{
												"always_allow": schema.SingleNestedAttribute{
													Computed: true,
													Validators: []validator.Object{
														objectvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("always_ask"), path.MatchRelative().AtParent().AtName("auto")),
													},
													CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyDataSourceModelAlwaysAllow](ctx),
													Attributes: map[string]schema.Attribute{},
												},
												"always_ask": schema.SingleNestedAttribute{
													Computed:   true,
													CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyDataSourceModelAlwaysAsk](ctx),
													Attributes: map[string]schema.Attribute{},
												},
												"auto": schema.SingleNestedAttribute{
													Computed:   true,
													CustomType: customfield.NewNestedObjectType[BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyDataSourceModelAuto](ctx),
													Attributes: map[string]schema.Attribute{},
												},
											},
										},
									},
								},
							},
						},
					},
					Validators: []validator.Object{},
				},
			},
		},
	}
}

func (d *BetaBedrockAgentDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = DataSourceSchema(ctx)
}

func (d *BetaBedrockAgentDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{}
}

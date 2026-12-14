// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_bedrock_agent

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaBedrockAgentModel struct {
	ID                types.String                                                  `tfsdk:"id" json:"id,computed"`
	ExecutionIdentity *BetaBedrockAgentExecutionIdentityModel                       `tfsdk:"execution_identity" json:"execution_identity,required,create_only"`
	Name              types.String                                                  `tfsdk:"name" json:"name,required"`
	Model             *BetaBedrockAgentModelModel                                   `tfsdk:"model" json:"model,required"`
	Description       types.String                                                  `tfsdk:"description" json:"description,optional"`
	System            types.String                                                  `tfsdk:"system" json:"system,optional"`
	Metadata          customfield.Map[types.String]                                 `tfsdk:"metadata" json:"metadata,optional"`
	MCPServers        customfield.NestedObjectList[BetaBedrockAgentMCPServersModel] `tfsdk:"mcp_servers" json:"mcp_servers,optional"`
	Multiagent        *BetaBedrockAgentMultiagentModel                              `tfsdk:"multiagent" json:"multiagent,optional"`
	Skills            customfield.NestedObjectList[BetaBedrockAgentSkillsModel]     `tfsdk:"skills" json:"skills,optional"`
	Tools             customfield.NestedObjectList[BetaBedrockAgentToolsModel]      `tfsdk:"tools" json:"tools,optional"`
	Betas             customfield.List[types.String]                                `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt        timetypes.RFC3339                                             `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt         timetypes.RFC3339                                             `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	ResourceARN       types.String                                                  `tfsdk:"resource_arn" json:"resource_arn,computed"`
	UpdatedAt         timetypes.RFC3339                                             `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Version           types.Int64                                                   `tfsdk:"version" json:"version,computed,force_encode,encode_state_for_unknown"`
	CreatedBy         customfield.NestedObject[BetaBedrockAgentCreatedByModel]      `tfsdk:"created_by" json:"created_by,computed"`

	// DeletionProtection is the provider's own setting: the API has no such field.
	DeletionProtection types.Bool `tfsdk:"deletion_protection"`
}

func (m BetaBedrockAgentModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaBedrockAgentModel) MarshalJSONForUpdate(state BetaBedrockAgentModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type BetaBedrockAgentExecutionIdentityModel struct {
	AWSRole *BetaBedrockAgentExecutionIdentityModelAWSRole `tfsdk:"aws_role" json:"aws_role,required"`
}

type BetaBedrockAgentExecutionIdentityModelAWSRole struct {
	RoleARN types.String `tfsdk:"role_arn" json:"role_arn,optional"`
}

type BetaBedrockAgentModelModel struct {
	ID           types.String                                               `tfsdk:"id" json:"id,required"`
	Effort       customfield.NestedObject[BetaBedrockAgentModelEffortModel] `tfsdk:"effort" json:"effort,computed_optional"`
	InferenceGeo types.String                                               `tfsdk:"inference_geo" json:"inference_geo,computed"`
	Speed        types.String                                               `tfsdk:"speed" json:"speed,computed"`
}

type BetaBedrockAgentModelEffortModel struct {
	Low    *BetaBedrockAgentModelEffortModelLow    `tfsdk:"low" json:"low,optional"`
	Medium *BetaBedrockAgentModelEffortModelMedium `tfsdk:"medium" json:"medium,optional"`
	High   *BetaBedrockAgentModelEffortModelHigh   `tfsdk:"high" json:"high,optional"`
	Xhigh  *BetaBedrockAgentModelEffortModelXhigh  `tfsdk:"xhigh" json:"xhigh,optional"`
	Max    *BetaBedrockAgentModelEffortModelMax    `tfsdk:"max" json:"max,optional"`
}

type BetaBedrockAgentModelEffortModelLow struct {
}

type BetaBedrockAgentModelEffortModelMedium struct {
}

type BetaBedrockAgentModelEffortModelHigh struct {
}

type BetaBedrockAgentModelEffortModelXhigh struct {
}

type BetaBedrockAgentModelEffortModelMax struct {
}

type BetaBedrockAgentMCPServersModel struct {
	AWSAgentcoreGateway *BetaBedrockAgentMCPServersModelAWSAgentcoreGateway `tfsdk:"aws_agentcore_gateway" json:"aws_agentcore_gateway,required"`
}

type BetaBedrockAgentMCPServersModelAWSAgentcoreGateway struct {
	GatewayARN types.String `tfsdk:"gateway_arn" json:"gateway_arn,optional"`
	Name       types.String `tfsdk:"name" json:"name,optional"`
}

type BetaBedrockAgentMultiagentModel struct {
	Coordinator *BetaBedrockAgentMultiagentModelCoordinator `tfsdk:"coordinator" json:"coordinator,required"`
}

type BetaBedrockAgentMultiagentModelCoordinator struct {
	Agents customfield.NestedObjectList[BetaBedrockAgentMultiagentCoordinatorAgentsModel] `tfsdk:"agents" json:"agents,optional"`
}

type BetaBedrockAgentMultiagentCoordinatorAgentsModel struct {
	Agent *BetaBedrockAgentMultiagentCoordinatorAgentsModelAgent `tfsdk:"agent" json:"agent,optional"`
	Self  *BetaBedrockAgentMultiagentCoordinatorAgentsModelSelf  `tfsdk:"self" json:"self,optional,no_refresh"`
}

type BetaBedrockAgentMultiagentCoordinatorAgentsModelAgent struct {
	ID      types.String `tfsdk:"id" json:"id,optional"`
	Version types.Int64  `tfsdk:"version" json:"version,computed_optional"`
}

type BetaBedrockAgentMultiagentCoordinatorAgentsModelSelf struct {
}

type BetaBedrockAgentSkillsModel struct {
	SandboxPath *BetaBedrockAgentSkillsModelSandboxPath `tfsdk:"sandbox_path" json:"sandbox_path,optional"`
	S3Mount     *BetaBedrockAgentSkillsModelS3Mount     `tfsdk:"s3_mount" json:"s3_mount,optional"`
}

type BetaBedrockAgentSkillsModelSandboxPath struct {
	Path types.String `tfsdk:"path" json:"path,optional"`
}

type BetaBedrockAgentSkillsModelS3Mount struct {
	MountPath types.String          `tfsdk:"mount_path" json:"mount_path,optional"`
	Region    types.String          `tfsdk:"region" json:"region,optional"`
	S3URI     customfield.URLString `tfsdk:"s3_uri" json:"s3_uri,optional"`
}

type BetaBedrockAgentToolsModel struct {
	AgentToolset20260401  *BetaBedrockAgentToolsModelAgentToolset20260401  `tfsdk:"agent_toolset_20260401" json:"agent_toolset_20260401,optional"`
	MCPToolset            *BetaBedrockAgentToolsModelMCPToolset            `tfsdk:"mcp_toolset" json:"mcp_toolset,optional"`
	Custom                *BetaBedrockAgentToolsModelCustom                `tfsdk:"custom" json:"custom,optional"`
	MemoryToolset20261030 *BetaBedrockAgentToolsModelMemoryToolset20261030 `tfsdk:"memory_toolset_20261030" json:"memory_toolset_20261030,optional"`
}

type BetaBedrockAgentToolsModelAgentToolset20260401 struct {
	Configs       customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsModel]   `tfsdk:"configs" json:"configs,computed_optional"`
	DefaultConfig customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401DefaultConfigModel] `tfsdk:"default_config" json:"default_config,computed_optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModel struct {
	Bash      *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelBash      `tfsdk:"bash" json:"bash,optional"`
	Edit      *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelEdit      `tfsdk:"edit" json:"edit,optional"`
	Read      *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelRead      `tfsdk:"read" json:"read,optional"`
	Write     *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWrite     `tfsdk:"write" json:"write,optional"`
	Glob      *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelGlob      `tfsdk:"glob" json:"glob,optional"`
	Grep      *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelGrep      `tfsdk:"grep" json:"grep,optional"`
	WebFetch  *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWebFetch  `tfsdk:"web_fetch" json:"web_fetch,optional"`
	WebSearch *BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWebSearch `tfsdk:"web_search" json:"web_search,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelBash struct {
	Enabled          types.Bool                                                                                          `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelEdit struct {
	Enabled          types.Bool                                                                                          `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelRead struct {
	Enabled          types.Bool                                                                                          `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWrite struct {
	Enabled          types.Bool                                                                                           `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelGlob struct {
	Enabled          types.Bool                                                                                          `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelGrep struct {
	Enabled          types.Bool                                                                                          `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWebFetch struct {
	AllowedDomains   customfield.List[customfield.DomainString]                                                              `tfsdk:"allowed_domains" json:"allowed_domains,optional"`
	BlockedDomains   customfield.List[customfield.DomainString]                                                              `tfsdk:"blocked_domains" json:"blocked_domains,optional"`
	Enabled          types.Bool                                                                                              `tfsdk:"enabled" json:"enabled,computed_optional"`
	MaxContentTokens types.Int64                                                                                             `tfsdk:"max_content_tokens" json:"max_content_tokens,optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
	URLSources       *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesModel                                `tfsdk:"url_sources" json:"url_sources,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesModel struct {
	ClientToolResults *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel `tfsdk:"client_tool_results" json:"client_tool_results,optional"`
	ServerToolResults *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel `tfsdk:"server_tool_results" json:"server_tool_results,optional"`
	UserInput         *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputModel         `tfsdk:"user_input" json:"user_input,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel struct {
	All    *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelAll    `tfsdk:"all" json:"all,optional"`
	None   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelNone   `tfsdk:"none" json:"none,optional"`
	Only   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelOnly   `tfsdk:"only" json:"only,optional"`
	Except *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelExcept `tfsdk:"except" json:"except,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelAll struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelNone struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelOnly struct {
	Tools customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsModel] `tfsdk:"tools" json:"tools,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
	Type string       `tfsdk:"-" json:"type" default:"tool_reference"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelExcept struct {
	Tools customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsModel] `tfsdk:"tools" json:"tools,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
	Type string       `tfsdk:"-" json:"type" default:"tool_reference"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel struct {
	All    *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelAll    `tfsdk:"all" json:"all,optional"`
	None   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelNone   `tfsdk:"none" json:"none,optional"`
	Only   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelOnly   `tfsdk:"only" json:"only,optional"`
	Except *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelExcept `tfsdk:"except" json:"except,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelAll struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelNone struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelOnly struct {
	Tools customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsModel] `tfsdk:"tools" json:"tools,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
	Type string       `tfsdk:"-" json:"type" default:"tool_reference"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelExcept struct {
	Tools customfield.NestedObjectList[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsModel] `tfsdk:"tools" json:"tools,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsModel struct {
	Name types.String `tfsdk:"name" json:"name,required"`
	Type string       `tfsdk:"-" json:"type" default:"tool_reference"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputModel struct {
	All  *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputModelAll  `tfsdk:"all" json:"all,optional"`
	None *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputModelNone `tfsdk:"none" json:"none,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputModelAll struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputModelNone struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWebSearch struct {
	AllowedDomains   customfield.List[customfield.DomainString]                                                               `tfsdk:"allowed_domains" json:"allowed_domains,optional"`
	BlockedDomains   customfield.List[customfield.DomainString]                                                               `tfsdk:"blocked_domains" json:"blocked_domains,optional"`
	Enabled          types.Bool                                                                                               `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
	UserLocation     *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationModel                              `tfsdk:"user_location" json:"user_location,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationModel struct {
	City     types.String `tfsdk:"city" json:"city,optional"`
	Country  types.String `tfsdk:"country" json:"country,optional"`
	Region   types.String `tfsdk:"region" json:"region,optional"`
	Timezone types.String `tfsdk:"timezone" json:"timezone,optional"`
	Type     string       `tfsdk:"-" json:"type" default:"approximate"`
}

type BetaBedrockAgentToolsAgentToolset20260401DefaultConfigModel struct {
	Enabled          types.Bool                                                                                            `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsModelMCPToolset struct {
	MCPServerName types.String                                                                `tfsdk:"mcp_server_name" json:"mcp_server_name,optional"`
	Configs       customfield.NestedObjectList[BetaBedrockAgentToolsMCPToolsetConfigsModel]   `tfsdk:"configs" json:"configs,computed_optional"`
	DefaultConfig customfield.NestedObject[BetaBedrockAgentToolsMCPToolsetDefaultConfigModel] `tfsdk:"default_config" json:"default_config,computed_optional"`
}

type BetaBedrockAgentToolsMCPToolsetConfigsModel struct {
	Name             types.String                                                                          `tfsdk:"name" json:"name,required"`
	Enabled          types.Bool                                                                            `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
}

type BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsMCPToolsetDefaultConfigModel struct {
	Enabled          types.Bool                                                                                  `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
}

type BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsModelCustom struct {
	Description      types.String                                                               `tfsdk:"description" json:"description,optional"`
	InputSchema      jsontypes.Normalized                                                       `tfsdk:"input_schema" json:"input_schema,optional"`
	Name             types.String                                                               `tfsdk:"name" json:"name,optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsCustomPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
}

type BetaBedrockAgentToolsCustomPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsCustomPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsCustomPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsCustomPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsCustomPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsCustomPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsCustomPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsModelMemoryToolset20261030 struct {
	Configs       customfield.NestedObjectList[BetaBedrockAgentToolsMemoryToolset20261030ConfigsModel]   `tfsdk:"configs" json:"configs,computed_optional"`
	DefaultConfig customfield.NestedObject[BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigModel] `tfsdk:"default_config" json:"default_config,computed_optional"`
}

type BetaBedrockAgentToolsMemoryToolset20261030ConfigsModel struct {
	Name             types.String                                                                                     `tfsdk:"name" json:"name,required"`
	Enabled          types.Bool                                                                                       `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
	Type             types.String                                                                                     `tfsdk:"type" json:"type,computed_optional"`
}

type BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigModel struct {
	Enabled          types.Bool                                                                                             `tfsdk:"enabled" json:"enabled,computed_optional"`
	PermissionPolicy customfield.NestedObject[BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModel] `tfsdk:"permission_policy" json:"permission_policy,computed_optional"`
}

type BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModel struct {
	AlwaysAllow *BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,optional"`
	AlwaysAsk   *BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,optional"`
	Auto        *BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModelAuto        `tfsdk:"auto" json:"auto,optional"`
}

type BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModelAlwaysAllow struct {
}

type BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModelAlwaysAsk struct {
}

type BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModelAuto struct {
}

type BetaBedrockAgentCreatedByModel struct {
	PersonActor   *BetaBedrockAgentCreatedByModelPersonActor   `tfsdk:"person_actor" json:"person_actor,computed"`
	RoleActor     *BetaBedrockAgentCreatedByModelRoleActor     `tfsdk:"role_actor" json:"role_actor,computed"`
	IAMUserActor  *BetaBedrockAgentCreatedByModelIAMUserActor  `tfsdk:"iam_user_actor" json:"iam_user_actor,computed"`
	RootUserActor *BetaBedrockAgentCreatedByModelRootUserActor `tfsdk:"root_user_actor" json:"root_user_actor,computed"`
}

type BetaBedrockAgentCreatedByModelPersonActor struct {
	Issuer  types.String `tfsdk:"issuer" json:"issuer,computed"`
	Subject types.String `tfsdk:"subject" json:"subject,computed"`
}

type BetaBedrockAgentCreatedByModelRoleActor struct {
	ARN    types.String `tfsdk:"arn" json:"arn,computed"`
	RoleID types.String `tfsdk:"role_id" json:"role_id,computed"`
}

type BetaBedrockAgentCreatedByModelIAMUserActor struct {
	ARN       types.String `tfsdk:"arn" json:"arn,computed"`
	IAMUserID types.String `tfsdk:"iam_user_id" json:"iam_user_id,computed"`
}

type BetaBedrockAgentCreatedByModelRootUserActor struct {
	ARN types.String `tfsdk:"arn" json:"arn,computed"`
}

func (u *BetaBedrockAgentExecutionIdentityModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "aws_role":

		if u.AWSRole == nil {
			u.AWSRole = new(BetaBedrockAgentExecutionIdentityModelAWSRole)
		}
		return apijson.Unmarshal(raw, u.AWSRole)
	default:
		u.AWSRole = nil
	}
	return nil
}

func (u *BetaBedrockAgentExecutionIdentityModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AWSRole != nil:
		return apijson.UnmarshalComputed(raw, u.AWSRole)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentExecutionIdentityModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentExecutionIdentityModel](state)
	switch {
	case u.AWSRole != nil:
		return apijson.MarshalVariant(u.AWSRole, prior, "AWSRole", update, "type", "aws_role")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentModelEffortModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "low":
		u.Medium = nil
		u.High = nil
		u.Xhigh = nil
		u.Max = nil
		if u.Low == nil {
			u.Low = new(BetaBedrockAgentModelEffortModelLow)
		}
		return apijson.Unmarshal(raw, u.Low)
	case "medium":
		u.Low = nil
		u.High = nil
		u.Xhigh = nil
		u.Max = nil
		if u.Medium == nil {
			u.Medium = new(BetaBedrockAgentModelEffortModelMedium)
		}
		return apijson.Unmarshal(raw, u.Medium)
	case "high":
		u.Low = nil
		u.Medium = nil
		u.Xhigh = nil
		u.Max = nil
		if u.High == nil {
			u.High = new(BetaBedrockAgentModelEffortModelHigh)
		}
		return apijson.Unmarshal(raw, u.High)
	case "xhigh":
		u.Low = nil
		u.Medium = nil
		u.High = nil
		u.Max = nil
		if u.Xhigh == nil {
			u.Xhigh = new(BetaBedrockAgentModelEffortModelXhigh)
		}
		return apijson.Unmarshal(raw, u.Xhigh)
	case "max":
		u.Low = nil
		u.Medium = nil
		u.High = nil
		u.Xhigh = nil
		if u.Max == nil {
			u.Max = new(BetaBedrockAgentModelEffortModelMax)
		}
		return apijson.Unmarshal(raw, u.Max)
	default:
		u.Low = nil
		u.Medium = nil
		u.High = nil
		u.Xhigh = nil
		u.Max = nil
	}
	return nil
}

func (u *BetaBedrockAgentModelEffortModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Low != nil:
		return apijson.UnmarshalComputed(raw, u.Low)
	case u.Medium != nil:
		return apijson.UnmarshalComputed(raw, u.Medium)
	case u.High != nil:
		return apijson.UnmarshalComputed(raw, u.High)
	case u.Xhigh != nil:
		return apijson.UnmarshalComputed(raw, u.Xhigh)
	case u.Max != nil:
		return apijson.UnmarshalComputed(raw, u.Max)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentModelEffortModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentModelEffortModel](state)
	switch {
	case u.Low != nil:
		return apijson.MarshalVariant(u.Low, prior, "Low", update, "type", "low")
	case u.Medium != nil:
		return apijson.MarshalVariant(u.Medium, prior, "Medium", update, "type", "medium")
	case u.High != nil:
		return apijson.MarshalVariant(u.High, prior, "High", update, "type", "high")
	case u.Xhigh != nil:
		return apijson.MarshalVariant(u.Xhigh, prior, "Xhigh", update, "type", "xhigh")
	case u.Max != nil:
		return apijson.MarshalVariant(u.Max, prior, "Max", update, "type", "max")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentMCPServersModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "aws_agentcore_gateway":

		if u.AWSAgentcoreGateway == nil {
			u.AWSAgentcoreGateway = new(BetaBedrockAgentMCPServersModelAWSAgentcoreGateway)
		}
		return apijson.Unmarshal(raw, u.AWSAgentcoreGateway)
	default:
		u.AWSAgentcoreGateway = nil
	}
	return nil
}

func (u *BetaBedrockAgentMCPServersModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AWSAgentcoreGateway != nil:
		return apijson.UnmarshalComputed(raw, u.AWSAgentcoreGateway)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentMCPServersModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentMCPServersModel](state)
	switch {
	case u.AWSAgentcoreGateway != nil:
		return apijson.MarshalVariant(u.AWSAgentcoreGateway, prior, "AWSAgentcoreGateway", update, "type", "aws_agentcore_gateway")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentMultiagentModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "coordinator":

		if u.Coordinator == nil {
			u.Coordinator = new(BetaBedrockAgentMultiagentModelCoordinator)
		}
		return apijson.Unmarshal(raw, u.Coordinator)
	default:
		u.Coordinator = nil
	}
	return nil
}

func (u *BetaBedrockAgentMultiagentModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Coordinator != nil:
		return apijson.UnmarshalComputed(raw, u.Coordinator)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentMultiagentModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentMultiagentModel](state)
	switch {
	case u.Coordinator != nil:
		return apijson.MarshalVariant(u.Coordinator, prior, "Coordinator", update, "type", "coordinator")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentMultiagentCoordinatorAgentsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	if u.Self != nil {
		return nil
	}
	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "agent":
		u.Self = nil
		if u.Agent == nil {
			u.Agent = new(BetaBedrockAgentMultiagentCoordinatorAgentsModelAgent)
		}
		return apijson.Unmarshal(raw, u.Agent)
	case "self":
		u.Agent = nil
		if u.Self == nil {
			u.Self = new(BetaBedrockAgentMultiagentCoordinatorAgentsModelSelf)
		}
		return apijson.Unmarshal(raw, u.Self)
	default:
		u.Agent = nil
		u.Self = nil
	}
	return nil
}

func (u *BetaBedrockAgentMultiagentCoordinatorAgentsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Agent != nil:
		return apijson.UnmarshalComputed(raw, u.Agent)
	case u.Self != nil:
		return apijson.UnmarshalComputed(raw, u.Self)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentMultiagentCoordinatorAgentsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentMultiagentCoordinatorAgentsModel](state)
	switch {
	case u.Agent != nil:
		return apijson.MarshalVariant(u.Agent, prior, "Agent", update, "type", "agent")
	case u.Self != nil:
		return apijson.MarshalVariant(u.Self, prior, "Self", update, "type", "self")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentSkillsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "sandbox_path":
		u.S3Mount = nil
		if u.SandboxPath == nil {
			u.SandboxPath = new(BetaBedrockAgentSkillsModelSandboxPath)
		}
		return apijson.Unmarshal(raw, u.SandboxPath)
	case "s3_mount":
		u.SandboxPath = nil
		if u.S3Mount == nil {
			u.S3Mount = new(BetaBedrockAgentSkillsModelS3Mount)
		}
		return apijson.Unmarshal(raw, u.S3Mount)
	default:
		u.SandboxPath = nil
		u.S3Mount = nil
	}
	return nil
}

func (u *BetaBedrockAgentSkillsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.SandboxPath != nil:
		return apijson.UnmarshalComputed(raw, u.SandboxPath)
	case u.S3Mount != nil:
		return apijson.UnmarshalComputed(raw, u.S3Mount)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentSkillsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentSkillsModel](state)
	switch {
	case u.SandboxPath != nil:
		return apijson.MarshalVariant(u.SandboxPath, prior, "SandboxPath", update, "type", "sandbox_path")
	case u.S3Mount != nil:
		return apijson.MarshalVariant(u.S3Mount, prior, "S3Mount", update, "type", "s3_mount")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "agent_toolset_20260401":
		u.MCPToolset = nil
		u.Custom = nil
		u.MemoryToolset20261030 = nil
		if u.AgentToolset20260401 == nil {
			u.AgentToolset20260401 = new(BetaBedrockAgentToolsModelAgentToolset20260401)
		}
		return apijson.Unmarshal(raw, u.AgentToolset20260401)
	case "mcp_toolset":
		u.AgentToolset20260401 = nil
		u.Custom = nil
		u.MemoryToolset20261030 = nil
		if u.MCPToolset == nil {
			u.MCPToolset = new(BetaBedrockAgentToolsModelMCPToolset)
		}
		return apijson.Unmarshal(raw, u.MCPToolset)
	case "custom":
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.MemoryToolset20261030 = nil
		if u.Custom == nil {
			u.Custom = new(BetaBedrockAgentToolsModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	case "memory_toolset_20261030":
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.Custom = nil
		if u.MemoryToolset20261030 == nil {
			u.MemoryToolset20261030 = new(BetaBedrockAgentToolsModelMemoryToolset20261030)
		}
		return apijson.Unmarshal(raw, u.MemoryToolset20261030)
	default:
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.Custom = nil
		u.MemoryToolset20261030 = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AgentToolset20260401 != nil:
		return apijson.UnmarshalComputed(raw, u.AgentToolset20260401)
	case u.MCPToolset != nil:
		return apijson.UnmarshalComputed(raw, u.MCPToolset)
	case u.Custom != nil:
		return apijson.UnmarshalComputed(raw, u.Custom)
	case u.MemoryToolset20261030 != nil:
		return apijson.UnmarshalComputed(raw, u.MemoryToolset20261030)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsModel](state)
	switch {
	case u.AgentToolset20260401 != nil:
		return apijson.MarshalVariant(u.AgentToolset20260401, prior, "AgentToolset20260401", update, "type", "agent_toolset_20260401")
	case u.MCPToolset != nil:
		return apijson.MarshalVariant(u.MCPToolset, prior, "MCPToolset", update, "type", "mcp_toolset")
	case u.Custom != nil:
		return apijson.MarshalVariant(u.Custom, prior, "Custom", update, "type", "custom")
	case u.MemoryToolset20261030 != nil:
		return apijson.MarshalVariant(u.MemoryToolset20261030, prior, "MemoryToolset20261030", update, "type", "memory_toolset_20261030")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "bash":
		u.Edit = nil
		u.Read = nil
		u.Write = nil
		u.Glob = nil
		u.Grep = nil
		u.WebFetch = nil
		u.WebSearch = nil
		if u.Bash == nil {
			u.Bash = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelBash)
		}
		return apijson.Unmarshal(raw, u.Bash)
	case "edit":
		u.Bash = nil
		u.Read = nil
		u.Write = nil
		u.Glob = nil
		u.Grep = nil
		u.WebFetch = nil
		u.WebSearch = nil
		if u.Edit == nil {
			u.Edit = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelEdit)
		}
		return apijson.Unmarshal(raw, u.Edit)
	case "read":
		u.Bash = nil
		u.Edit = nil
		u.Write = nil
		u.Glob = nil
		u.Grep = nil
		u.WebFetch = nil
		u.WebSearch = nil
		if u.Read == nil {
			u.Read = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelRead)
		}
		return apijson.Unmarshal(raw, u.Read)
	case "write":
		u.Bash = nil
		u.Edit = nil
		u.Read = nil
		u.Glob = nil
		u.Grep = nil
		u.WebFetch = nil
		u.WebSearch = nil
		if u.Write == nil {
			u.Write = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWrite)
		}
		return apijson.Unmarshal(raw, u.Write)
	case "glob":
		u.Bash = nil
		u.Edit = nil
		u.Read = nil
		u.Write = nil
		u.Grep = nil
		u.WebFetch = nil
		u.WebSearch = nil
		if u.Glob == nil {
			u.Glob = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelGlob)
		}
		return apijson.Unmarshal(raw, u.Glob)
	case "grep":
		u.Bash = nil
		u.Edit = nil
		u.Read = nil
		u.Write = nil
		u.Glob = nil
		u.WebFetch = nil
		u.WebSearch = nil
		if u.Grep == nil {
			u.Grep = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelGrep)
		}
		return apijson.Unmarshal(raw, u.Grep)
	case "web_fetch":
		u.Bash = nil
		u.Edit = nil
		u.Read = nil
		u.Write = nil
		u.Glob = nil
		u.Grep = nil
		u.WebSearch = nil
		if u.WebFetch == nil {
			u.WebFetch = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWebFetch)
		}
		return apijson.Unmarshal(raw, u.WebFetch)
	case "web_search":
		u.Bash = nil
		u.Edit = nil
		u.Read = nil
		u.Write = nil
		u.Glob = nil
		u.Grep = nil
		u.WebFetch = nil
		if u.WebSearch == nil {
			u.WebSearch = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsModelWebSearch)
		}
		return apijson.Unmarshal(raw, u.WebSearch)
	default:
		u.Bash = nil
		u.Edit = nil
		u.Read = nil
		u.Write = nil
		u.Glob = nil
		u.Grep = nil
		u.WebFetch = nil
		u.WebSearch = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Bash != nil:
		return apijson.UnmarshalComputed(raw, u.Bash)
	case u.Edit != nil:
		return apijson.UnmarshalComputed(raw, u.Edit)
	case u.Read != nil:
		return apijson.UnmarshalComputed(raw, u.Read)
	case u.Write != nil:
		return apijson.UnmarshalComputed(raw, u.Write)
	case u.Glob != nil:
		return apijson.UnmarshalComputed(raw, u.Glob)
	case u.Grep != nil:
		return apijson.UnmarshalComputed(raw, u.Grep)
	case u.WebFetch != nil:
		return apijson.UnmarshalComputed(raw, u.WebFetch)
	case u.WebSearch != nil:
		return apijson.UnmarshalComputed(raw, u.WebSearch)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsModel](state)
	switch {
	case u.Bash != nil:
		return apijson.MarshalVariant(u.Bash, prior, "Bash", update, "name", "bash", "type", "bash")
	case u.Edit != nil:
		return apijson.MarshalVariant(u.Edit, prior, "Edit", update, "name", "edit", "type", "edit")
	case u.Read != nil:
		return apijson.MarshalVariant(u.Read, prior, "Read", update, "name", "read", "type", "read")
	case u.Write != nil:
		return apijson.MarshalVariant(u.Write, prior, "Write", update, "name", "write", "type", "write")
	case u.Glob != nil:
		return apijson.MarshalVariant(u.Glob, prior, "Glob", update, "name", "glob", "type", "glob")
	case u.Grep != nil:
		return apijson.MarshalVariant(u.Grep, prior, "Grep", update, "name", "grep", "type", "grep")
	case u.WebFetch != nil:
		return apijson.MarshalVariant(u.WebFetch, prior, "WebFetch", update, "name", "web_fetch", "type", "web_fetch")
	case u.WebSearch != nil:
		return apijson.MarshalVariant(u.WebSearch, prior, "WebSearch", update, "name", "web_search", "type", "web_search")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "all":
		u.None = nil
		u.Only = nil
		u.Except = nil
		if u.All == nil {
			u.All = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModelExcept)
		}
		return apijson.Unmarshal(raw, u.Except)
	default:
		u.All = nil
		u.None = nil
		u.Only = nil
		u.Except = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.All != nil:
		return apijson.UnmarshalComputed(raw, u.All)
	case u.None != nil:
		return apijson.UnmarshalComputed(raw, u.None)
	case u.Only != nil:
		return apijson.UnmarshalComputed(raw, u.Only)
	case u.Except != nil:
		return apijson.UnmarshalComputed(raw, u.Except)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsModel](state)
	switch {
	case u.All != nil:
		return apijson.MarshalVariant(u.All, prior, "All", update, "type", "all")
	case u.None != nil:
		return apijson.MarshalVariant(u.None, prior, "None", update, "type", "none")
	case u.Only != nil:
		return apijson.MarshalVariant(u.Only, prior, "Only", update, "type", "only")
	case u.Except != nil:
		return apijson.MarshalVariant(u.Except, prior, "Except", update, "type", "except")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "all":
		u.None = nil
		u.Only = nil
		u.Except = nil
		if u.All == nil {
			u.All = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModelExcept)
		}
		return apijson.Unmarshal(raw, u.Except)
	default:
		u.All = nil
		u.None = nil
		u.Only = nil
		u.Except = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.All != nil:
		return apijson.UnmarshalComputed(raw, u.All)
	case u.None != nil:
		return apijson.UnmarshalComputed(raw, u.None)
	case u.Only != nil:
		return apijson.UnmarshalComputed(raw, u.Only)
	case u.Except != nil:
		return apijson.UnmarshalComputed(raw, u.Except)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsModel](state)
	switch {
	case u.All != nil:
		return apijson.MarshalVariant(u.All, prior, "All", update, "type", "all")
	case u.None != nil:
		return apijson.MarshalVariant(u.None, prior, "None", update, "type", "none")
	case u.Only != nil:
		return apijson.MarshalVariant(u.Only, prior, "Only", update, "type", "only")
	case u.Except != nil:
		return apijson.MarshalVariant(u.Except, prior, "Except", update, "type", "except")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "all":
		u.None = nil
		if u.All == nil {
			u.All = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		if u.None == nil {
			u.None = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	default:
		u.All = nil
		u.None = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.All != nil:
		return apijson.UnmarshalComputed(raw, u.All)
	case u.None != nil:
		return apijson.UnmarshalComputed(raw, u.None)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputModel](state)
	switch {
	case u.All != nil:
		return apijson.MarshalVariant(u.All, prior, "All", update, "type", "all")
	case u.None != nil:
		return apijson.MarshalVariant(u.None, prior, "None", update, "type", "none")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsMCPToolsetConfigsPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsMCPToolsetDefaultConfigPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsCustomPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsCustomPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsCustomPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsCustomPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsCustomPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsCustomPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsCustomPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsMemoryToolset20261030ConfigsPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AlwaysAsk = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AlwaysAsk != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAsk)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentToolsMemoryToolset20261030DefaultConfigPermissionPolicyModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AlwaysAsk != nil:
		return apijson.MarshalVariant(u.AlwaysAsk, prior, "AlwaysAsk", update, "type", "always_ask")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaBedrockAgentCreatedByModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "person_actor":
		u.RoleActor = nil
		u.IAMUserActor = nil
		u.RootUserActor = nil
		if u.PersonActor == nil {
			u.PersonActor = new(BetaBedrockAgentCreatedByModelPersonActor)
		}
		return apijson.Unmarshal(raw, u.PersonActor)
	case "role_actor":
		u.PersonActor = nil
		u.IAMUserActor = nil
		u.RootUserActor = nil
		if u.RoleActor == nil {
			u.RoleActor = new(BetaBedrockAgentCreatedByModelRoleActor)
		}
		return apijson.Unmarshal(raw, u.RoleActor)
	case "iam_user_actor":
		u.PersonActor = nil
		u.RoleActor = nil
		u.RootUserActor = nil
		if u.IAMUserActor == nil {
			u.IAMUserActor = new(BetaBedrockAgentCreatedByModelIAMUserActor)
		}
		return apijson.Unmarshal(raw, u.IAMUserActor)
	case "root_user_actor":
		u.PersonActor = nil
		u.RoleActor = nil
		u.IAMUserActor = nil
		if u.RootUserActor == nil {
			u.RootUserActor = new(BetaBedrockAgentCreatedByModelRootUserActor)
		}
		return apijson.Unmarshal(raw, u.RootUserActor)
	default:
		u.PersonActor = nil
		u.RoleActor = nil
		u.IAMUserActor = nil
		u.RootUserActor = nil
	}
	return nil
}

func (u *BetaBedrockAgentCreatedByModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.PersonActor != nil:
		return apijson.UnmarshalComputed(raw, u.PersonActor)
	case u.RoleActor != nil:
		return apijson.UnmarshalComputed(raw, u.RoleActor)
	case u.IAMUserActor != nil:
		return apijson.UnmarshalComputed(raw, u.IAMUserActor)
	case u.RootUserActor != nil:
		return apijson.UnmarshalComputed(raw, u.RootUserActor)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaBedrockAgentCreatedByModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaBedrockAgentCreatedByModel](state)
	switch {
	case u.PersonActor != nil:
		return apijson.MarshalVariant(u.PersonActor, prior, "PersonActor", update, "type", "person_actor")
	case u.RoleActor != nil:
		return apijson.MarshalVariant(u.RoleActor, prior, "RoleActor", update, "type", "role_actor")
	case u.IAMUserActor != nil:
		return apijson.MarshalVariant(u.IAMUserActor, prior, "IAMUserActor", update, "type", "iam_user_actor")
	case u.RootUserActor != nil:
		return apijson.MarshalVariant(u.RootUserActor, prior, "RootUserActor", update, "type", "root_user_actor")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

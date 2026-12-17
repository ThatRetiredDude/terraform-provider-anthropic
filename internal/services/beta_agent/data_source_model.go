// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_agent

import (
	"context"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaAgentDataSourceModel struct {
	ID                types.String                                                        `tfsdk:"id" path:"agent_id,computed" json:"id,computed"`
	AgentID           types.String                                                        `tfsdk:"agent_id" path:"agent_id,required"`
	Version           types.Int64                                                         `tfsdk:"version" query:"version,computed_optional" json:"version,computed"`
	Betas             customfield.List[types.String]                                      `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt        timetypes.RFC3339                                                   `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt         timetypes.RFC3339                                                   `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description       types.String                                                        `tfsdk:"description" json:"description,computed"`
	Name              types.String                                                        `tfsdk:"name" json:"name,computed"`
	System            types.String                                                        `tfsdk:"system" json:"system,computed"`
	UpdatedAt         timetypes.RFC3339                                                   `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Metadata          customfield.Map[types.String]                                       `tfsdk:"metadata" json:"metadata,computed"`
	ExecutionIdentity customfield.NestedObject[BetaAgentExecutionIdentityDataSourceModel] `tfsdk:"execution_identity" json:"execution_identity,computed"`
	MCPServers        customfield.NestedObjectList[BetaAgentMCPServersDataSourceModel]    `tfsdk:"mcp_servers" json:"mcp_servers,computed"`
	Model             customfield.NestedObject[BetaAgentModelDataSourceModel]             `tfsdk:"model" json:"model,computed"`
	Multiagent        customfield.NestedObject[BetaAgentMultiagentDataSourceModel]        `tfsdk:"multiagent" json:"multiagent,computed"`
	Skills            customfield.NestedObjectList[BetaAgentSkillsDataSourceModel]        `tfsdk:"skills" json:"skills,computed"`
	Tools             customfield.NestedObjectList[BetaAgentToolsDataSourceModel]         `tfsdk:"tools" json:"tools,computed"`
}

func (m *BetaAgentDataSourceModel) toReadParams(_ context.Context) (params anthropic.BetaAgentGetParams, diags diag.Diagnostics) {
	params = anthropic.BetaAgentGetParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.Version.IsNull() {
		params.Version = param.NewOpt(m.Version.ValueInt64())
	}

	return
}

type BetaAgentExecutionIdentityDataSourceModel struct {
	AWSRole        *BetaAgentExecutionIdentityDataSourceModelAWSRole        `tfsdk:"aws_role" json:"aws_role,computed"`
	ServiceAccount *BetaAgentExecutionIdentityDataSourceModelServiceAccount `tfsdk:"service_account" json:"service_account,computed"`
}

type BetaAgentExecutionIdentityDataSourceModelAWSRole struct {
	RoleARN types.String `tfsdk:"role_arn" json:"role_arn,computed"`
}

type BetaAgentExecutionIdentityDataSourceModelServiceAccount struct {
}

type BetaAgentMCPServersDataSourceModel struct {
	URL *BetaAgentMCPServersDataSourceModelURL `tfsdk:"url" json:"url,computed"`
}

type BetaAgentMCPServersDataSourceModelURL struct {
	Name   types.String                                                          `tfsdk:"name" json:"name,computed"`
	Skills customfield.NestedObject[BetaAgentMCPServersURLSkillsDataSourceModel] `tfsdk:"skills" json:"skills,computed"`
	URL    types.String                                                          `tfsdk:"url" json:"url,computed,sensitive"`
}

type BetaAgentMCPServersURLSkillsDataSourceModel struct {
	Enabled  *BetaAgentMCPServersURLSkillsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentMCPServersURLSkillsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentMCPServersURLSkillsDataSourceModelEnabled struct {
	DefaultConfig customfield.NestedObject[BetaAgentMCPServersURLSkillsEnabledDefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
}

type BetaAgentMCPServersURLSkillsEnabledDefaultConfigDataSourceModel struct {
	PermissionPolicy customfield.NestedObject[BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AskOnce     *BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAskOnce     `tfsdk:"ask_once" json:"ask_once,computed"`
	Auto        *BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAskOnce struct {
}

type BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentMCPServersURLSkillsDataSourceModelDisabled struct {
}

type BetaAgentModelDataSourceModel struct {
	ID           types.String                                                  `tfsdk:"id" json:"id,computed"`
	Effort       customfield.NestedObject[BetaAgentModelEffortDataSourceModel] `tfsdk:"effort" json:"effort,computed"`
	InferenceGeo types.String                                                  `tfsdk:"inference_geo" json:"inference_geo,computed"`
	Speed        types.String                                                  `tfsdk:"speed" json:"speed,computed"`
}

type BetaAgentModelEffortDataSourceModel struct {
	Low    *BetaAgentModelEffortDataSourceModelLow    `tfsdk:"low" json:"low,computed"`
	Medium *BetaAgentModelEffortDataSourceModelMedium `tfsdk:"medium" json:"medium,computed"`
	High   *BetaAgentModelEffortDataSourceModelHigh   `tfsdk:"high" json:"high,computed"`
	Xhigh  *BetaAgentModelEffortDataSourceModelXhigh  `tfsdk:"xhigh" json:"xhigh,computed"`
	Max    *BetaAgentModelEffortDataSourceModelMax    `tfsdk:"max" json:"max,computed"`
}

type BetaAgentModelEffortDataSourceModelLow struct {
}

type BetaAgentModelEffortDataSourceModelMedium struct {
}

type BetaAgentModelEffortDataSourceModelHigh struct {
}

type BetaAgentModelEffortDataSourceModelXhigh struct {
}

type BetaAgentModelEffortDataSourceModelMax struct {
}

type BetaAgentMultiagentDataSourceModel struct {
	Coordinator        *BetaAgentMultiagentDataSourceModelCoordinator        `tfsdk:"coordinator" json:"coordinator,computed"`
	Multiagent20261001 *BetaAgentMultiagentDataSourceModelMultiagent20261001 `tfsdk:"multiagent_20261001" json:"multiagent_20261001,computed"`
}

type BetaAgentMultiagentDataSourceModelCoordinator struct {
	Agents customfield.NestedObjectList[BetaAgentMultiagentCoordinatorAgentsDataSourceModel] `tfsdk:"agents" json:"agents,computed"`
}

type BetaAgentMultiagentCoordinatorAgentsDataSourceModel struct {
	Agent   *BetaAgentMultiagentCoordinatorAgentsDataSourceModelAgent   `tfsdk:"agent" json:"agent,computed"`
	Advisor *BetaAgentMultiagentCoordinatorAgentsDataSourceModelAdvisor `tfsdk:"advisor" json:"advisor,computed"`
}

type BetaAgentMultiagentCoordinatorAgentsDataSourceModelAgent struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaAgentMultiagentCoordinatorAgentsDataSourceModelAdvisor struct {
	Model types.String `tfsdk:"model" json:"model,computed"`
}

type BetaAgentMultiagentDataSourceModelMultiagent20261001 struct {
	Advisor   customfield.NestedObject[BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModel]   `tfsdk:"advisor" json:"advisor,computed"`
	Subagents customfield.NestedObject[BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModel] `tfsdk:"subagents" json:"subagents,computed"`
	Workflows customfield.NestedObject[BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModel] `tfsdk:"workflows" json:"workflows,computed"`
}

type BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModel struct {
	Enabled  *BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModelEnabled struct {
	Model types.String `tfsdk:"model" json:"model,computed"`
}

type BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModelDisabled struct {
}

type BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModel struct {
	Enabled  *BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModelEnabled struct {
	InlineAgents     customfield.NestedObject[BetaAgentMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModel]         `tfsdk:"inline_agents" json:"inline_agents,computed"`
	PredefinedAgents customfield.NestedObjectList[BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsDataSourceModel] `tfsdk:"predefined_agents" json:"predefined_agents,computed"`
}

type BetaAgentMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModel struct {
	Enabled  *BetaAgentMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModelEnabled struct {
}

type BetaAgentMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModelDisabled struct {
}

type BetaAgentMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsDataSourceModel struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModelDisabled struct {
}

type BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModel struct {
	Enabled  *BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled struct {
	InlineAgents     customfield.NestedObject[BetaAgentMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModel]         `tfsdk:"inline_agents" json:"inline_agents,computed"`
	PredefinedAgents customfield.NestedObjectList[BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsDataSourceModel] `tfsdk:"predefined_agents" json:"predefined_agents,computed"`
}

type BetaAgentMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModel struct {
	Enabled  *BetaAgentMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModelEnabled struct {
}

type BetaAgentMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModelDisabled struct {
}

type BetaAgentMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsDataSourceModel struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled struct {
}

type BetaAgentSkillsDataSourceModel struct {
	Anthropic *BetaAgentSkillsDataSourceModelAnthropic `tfsdk:"anthropic" json:"anthropic,computed"`
	Custom    *BetaAgentSkillsDataSourceModelCustom    `tfsdk:"custom" json:"custom,computed"`
}

type BetaAgentSkillsDataSourceModelAnthropic struct {
	SkillID types.String `tfsdk:"skill_id" json:"skill_id,computed"`
	Version types.String `tfsdk:"version" json:"version,computed"`
}

type BetaAgentSkillsDataSourceModelCustom struct {
	SkillID types.String `tfsdk:"skill_id" json:"skill_id,computed"`
	Version types.String `tfsdk:"version" json:"version,computed"`
}

type BetaAgentToolsDataSourceModel struct {
	AgentToolset20260401 *BetaAgentToolsDataSourceModelAgentToolset20260401 `tfsdk:"agent_toolset_20260401" json:"agent_toolset_20260401,computed"`
	MCPToolset           *BetaAgentToolsDataSourceModelMCPToolset           `tfsdk:"mcp_toolset" json:"mcp_toolset,computed"`
	Custom               *BetaAgentToolsDataSourceModelCustom               `tfsdk:"custom" json:"custom,computed"`
}

type BetaAgentToolsDataSourceModelAgentToolset20260401 struct {
	Configs       customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsDataSourceModel]   `tfsdk:"configs" json:"configs,computed"`
	DefaultConfig customfield.NestedObject[BetaAgentToolsAgentToolset20260401DefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModel struct {
	Bash      *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelBash      `tfsdk:"bash" json:"bash,computed"`
	Edit      *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelEdit      `tfsdk:"edit" json:"edit,computed"`
	Read      *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelRead      `tfsdk:"read" json:"read,computed"`
	Write     *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWrite     `tfsdk:"write" json:"write,computed"`
	Glob      *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelGlob      `tfsdk:"glob" json:"glob,computed"`
	Grep      *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelGrep      `tfsdk:"grep" json:"grep,computed"`
	WebFetch  *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWebFetch  `tfsdk:"web_fetch" json:"web_fetch,computed"`
	WebSearch *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWebSearch `tfsdk:"web_search" json:"web_search,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelBash struct {
	Enabled          types.Bool                                                                                             `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelEdit struct {
	Enabled          types.Bool                                                                                             `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelRead struct {
	Enabled          types.Bool                                                                                             `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWrite struct {
	Enabled          types.Bool                                                                                              `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelGlob struct {
	Enabled          types.Bool                                                                                             `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelGrep struct {
	Enabled          types.Bool                                                                                             `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWebFetch struct {
	Enabled          types.Bool                                                                                                 `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
	URLSources       customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesDataSourceModel]       `tfsdk:"url_sources" json:"url_sources,computed"`
	AllowedDomains   customfield.List[customfield.DomainString]                                                                 `tfsdk:"allowed_domains" json:"allowed_domains,computed"`
	BlockedDomains   customfield.List[customfield.DomainString]                                                                 `tfsdk:"blocked_domains" json:"blocked_domains,computed"`
	MaxContentTokens types.Int64                                                                                                `tfsdk:"max_content_tokens" json:"max_content_tokens,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesDataSourceModel struct {
	ClientToolResults customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel] `tfsdk:"client_tool_results" json:"client_tool_results,computed"`
	ServerToolResults customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel] `tfsdk:"server_tool_results" json:"server_tool_results,computed"`
	UserInput         customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel]         `tfsdk:"user_input" json:"user_input,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel struct {
	All    *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll    `tfsdk:"all" json:"all,computed"`
	None   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone   `tfsdk:"none" json:"none,computed"`
	Only   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly   `tfsdk:"only" json:"only,computed"`
	Except *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept `tfsdk:"except" json:"except,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly struct {
	Tools customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept struct {
	Tools customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel struct {
	All    *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll    `tfsdk:"all" json:"all,computed"`
	None   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone   `tfsdk:"none" json:"none,computed"`
	Only   *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly   `tfsdk:"only" json:"only,computed"`
	Except *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept `tfsdk:"except" json:"except,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly struct {
	Tools customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept struct {
	Tools customfield.NestedObjectList[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel struct {
	All  *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelAll  `tfsdk:"all" json:"all,computed"`
	None *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelNone `tfsdk:"none" json:"none,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelAll struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelNone struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWebSearch struct {
	Enabled          types.Bool                                                                                                  `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
	AllowedDomains   customfield.List[customfield.DomainString]                                                                  `tfsdk:"allowed_domains" json:"allowed_domains,computed"`
	BlockedDomains   customfield.List[customfield.DomainString]                                                                  `tfsdk:"blocked_domains" json:"blocked_domains,computed"`
	UserLocation     customfield.NestedObject[BetaAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationDataSourceModel]     `tfsdk:"user_location" json:"user_location,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentToolsAgentToolset20260401ConfigsWebSearchUserLocationDataSourceModel struct {
	City     types.String `tfsdk:"city" json:"city,computed"`
	Country  types.String `tfsdk:"country" json:"country,computed"`
	Region   types.String `tfsdk:"region" json:"region,computed"`
	Timezone types.String `tfsdk:"timezone" json:"timezone,computed"`
}

type BetaAgentToolsAgentToolset20260401DefaultConfigDataSourceModel struct {
	Enabled          types.Bool                                                                                               `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentToolsDataSourceModelMCPToolset struct {
	Configs       customfield.NestedObjectList[BetaAgentToolsMCPToolsetConfigsDataSourceModel]   `tfsdk:"configs" json:"configs,computed"`
	DefaultConfig customfield.NestedObject[BetaAgentToolsMCPToolsetDefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
	MCPServerName types.String                                                                   `tfsdk:"mcp_server_name" json:"mcp_server_name,computed"`
}

type BetaAgentToolsMCPToolsetConfigsDataSourceModel struct {
	Enabled          types.Bool                                                                               `tfsdk:"enabled" json:"enabled,computed"`
	Name             types.String                                                                             `tfsdk:"name" json:"name,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentToolsMCPToolsetDefaultConfigDataSourceModel struct {
	Enabled          types.Bool                                                                                     `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentToolsDataSourceModelCustom struct {
	Description      types.String                                                                  `tfsdk:"description" json:"description,computed"`
	InputSchema      jsontypes.Normalized                                                          `tfsdk:"input_schema" json:"input_schema,computed"`
	Name             types.String                                                                  `tfsdk:"name" json:"name,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentToolsCustomPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentToolsCustomPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentToolsCustomPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentToolsCustomPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentToolsCustomPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentToolsCustomPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentToolsCustomPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentToolsCustomPermissionPolicyDataSourceModelAuto struct {
}

func (u *BetaAgentExecutionIdentityDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "aws_role":
		u.ServiceAccount = nil
		if u.AWSRole == nil {
			u.AWSRole = new(BetaAgentExecutionIdentityDataSourceModelAWSRole)
		}
		return apijson.Unmarshal(raw, u.AWSRole)
	case "service_account":
		u.AWSRole = nil
		if u.ServiceAccount == nil {
			u.ServiceAccount = new(BetaAgentExecutionIdentityDataSourceModelServiceAccount)
		}
		return apijson.Unmarshal(raw, u.ServiceAccount)
	default:
		u.AWSRole = nil
		u.ServiceAccount = nil
	}
	return nil
}

func (u *BetaAgentExecutionIdentityDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AWSRole != nil:
		return apijson.UnmarshalComputed(raw, u.AWSRole)
	case u.ServiceAccount != nil:
		return apijson.UnmarshalComputed(raw, u.ServiceAccount)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentExecutionIdentityDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentExecutionIdentityDataSourceModel](state)
	switch {
	case u.AWSRole != nil:
		return apijson.MarshalVariant(u.AWSRole, prior, "AWSRole", update, "type", "aws_role")
	case u.ServiceAccount != nil:
		return apijson.MarshalVariant(u.ServiceAccount, prior, "ServiceAccount", update, "type", "service_account")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMCPServersDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "url":

		if u.URL == nil {
			u.URL = new(BetaAgentMCPServersDataSourceModelURL)
		}
		return apijson.Unmarshal(raw, u.URL)
	default:
		u.URL = nil
	}
	return nil
}

func (u *BetaAgentMCPServersDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.URL != nil:
		return apijson.UnmarshalComputed(raw, u.URL)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMCPServersDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMCPServersDataSourceModel](state)
	switch {
	case u.URL != nil:
		return apijson.MarshalVariant(u.URL, prior, "URL", update, "type", "url")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMCPServersURLSkillsDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "enabled":
		u.Disabled = nil
		if u.Enabled == nil {
			u.Enabled = new(BetaAgentMCPServersURLSkillsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentMCPServersURLSkillsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentMCPServersURLSkillsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Enabled != nil:
		return apijson.UnmarshalComputed(raw, u.Enabled)
	case u.Disabled != nil:
		return apijson.UnmarshalComputed(raw, u.Disabled)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMCPServersURLSkillsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMCPServersURLSkillsDataSourceModel](state)
	switch {
	case u.Enabled != nil:
		return apijson.MarshalVariant(u.Enabled, prior, "Enabled", update, "type", "enabled")
	case u.Disabled != nil:
		return apijson.MarshalVariant(u.Disabled, prior, "Disabled", update, "type", "disabled")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "always_allow":
		u.AskOnce = nil
		u.Auto = nil
		if u.AlwaysAllow == nil {
			u.AlwaysAllow = new(BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "ask_once":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AskOnce == nil {
			u.AskOnce = new(BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAskOnce)
		}
		return apijson.Unmarshal(raw, u.AskOnce)
	case "auto":
		u.AlwaysAllow = nil
		u.AskOnce = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AskOnce = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.AlwaysAllow != nil:
		return apijson.UnmarshalComputed(raw, u.AlwaysAllow)
	case u.AskOnce != nil:
		return apijson.UnmarshalComputed(raw, u.AskOnce)
	case u.Auto != nil:
		return apijson.UnmarshalComputed(raw, u.Auto)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModel](state)
	switch {
	case u.AlwaysAllow != nil:
		return apijson.MarshalVariant(u.AlwaysAllow, prior, "AlwaysAllow", update, "type", "always_allow")
	case u.AskOnce != nil:
		return apijson.MarshalVariant(u.AskOnce, prior, "AskOnce", update, "type", "ask_once")
	case u.Auto != nil:
		return apijson.MarshalVariant(u.Auto, prior, "Auto", update, "type", "auto")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentModelEffortDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Low = new(BetaAgentModelEffortDataSourceModelLow)
		}
		return apijson.Unmarshal(raw, u.Low)
	case "medium":
		u.Low = nil
		u.High = nil
		u.Xhigh = nil
		u.Max = nil
		if u.Medium == nil {
			u.Medium = new(BetaAgentModelEffortDataSourceModelMedium)
		}
		return apijson.Unmarshal(raw, u.Medium)
	case "high":
		u.Low = nil
		u.Medium = nil
		u.Xhigh = nil
		u.Max = nil
		if u.High == nil {
			u.High = new(BetaAgentModelEffortDataSourceModelHigh)
		}
		return apijson.Unmarshal(raw, u.High)
	case "xhigh":
		u.Low = nil
		u.Medium = nil
		u.High = nil
		u.Max = nil
		if u.Xhigh == nil {
			u.Xhigh = new(BetaAgentModelEffortDataSourceModelXhigh)
		}
		return apijson.Unmarshal(raw, u.Xhigh)
	case "max":
		u.Low = nil
		u.Medium = nil
		u.High = nil
		u.Xhigh = nil
		if u.Max == nil {
			u.Max = new(BetaAgentModelEffortDataSourceModelMax)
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

func (u *BetaAgentModelEffortDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentModelEffortDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentModelEffortDataSourceModel](state)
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

func (u *BetaAgentMultiagentDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "coordinator":
		u.Multiagent20261001 = nil
		if u.Coordinator == nil {
			u.Coordinator = new(BetaAgentMultiagentDataSourceModelCoordinator)
		}
		return apijson.Unmarshal(raw, u.Coordinator)
	case "multiagent_20261001":
		u.Coordinator = nil
		if u.Multiagent20261001 == nil {
			u.Multiagent20261001 = new(BetaAgentMultiagentDataSourceModelMultiagent20261001)
		}
		return apijson.Unmarshal(raw, u.Multiagent20261001)
	default:
		u.Coordinator = nil
		u.Multiagent20261001 = nil
	}
	return nil
}

func (u *BetaAgentMultiagentDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Coordinator != nil:
		return apijson.UnmarshalComputed(raw, u.Coordinator)
	case u.Multiagent20261001 != nil:
		return apijson.UnmarshalComputed(raw, u.Multiagent20261001)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentDataSourceModel](state)
	switch {
	case u.Coordinator != nil:
		return apijson.MarshalVariant(u.Coordinator, prior, "Coordinator", update, "type", "coordinator")
	case u.Multiagent20261001 != nil:
		return apijson.MarshalVariant(u.Multiagent20261001, prior, "Multiagent20261001", update, "type", "multiagent_20261001")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentCoordinatorAgentsDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "agent":
		u.Advisor = nil
		if u.Agent == nil {
			u.Agent = new(BetaAgentMultiagentCoordinatorAgentsDataSourceModelAgent)
		}
		return apijson.Unmarshal(raw, u.Agent)
	case "advisor":
		u.Agent = nil
		if u.Advisor == nil {
			u.Advisor = new(BetaAgentMultiagentCoordinatorAgentsDataSourceModelAdvisor)
		}
		return apijson.Unmarshal(raw, u.Advisor)
	default:
		u.Agent = nil
		u.Advisor = nil
	}
	return nil
}

func (u *BetaAgentMultiagentCoordinatorAgentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Agent != nil:
		return apijson.UnmarshalComputed(raw, u.Agent)
	case u.Advisor != nil:
		return apijson.UnmarshalComputed(raw, u.Advisor)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentCoordinatorAgentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentCoordinatorAgentsDataSourceModel](state)
	switch {
	case u.Agent != nil:
		return apijson.MarshalVariant(u.Agent, prior, "Agent", update, "type", "agent")
	case u.Advisor != nil:
		return apijson.MarshalVariant(u.Advisor, prior, "Advisor", update, "type", "advisor")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "enabled":
		u.Disabled = nil
		if u.Enabled == nil {
			u.Enabled = new(BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Enabled != nil:
		return apijson.UnmarshalComputed(raw, u.Enabled)
	case u.Disabled != nil:
		return apijson.UnmarshalComputed(raw, u.Disabled)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001AdvisorDataSourceModel](state)
	switch {
	case u.Enabled != nil:
		return apijson.MarshalVariant(u.Enabled, prior, "Enabled", update, "type", "enabled")
	case u.Disabled != nil:
		return apijson.MarshalVariant(u.Disabled, prior, "Disabled", update, "type", "disabled")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "enabled":
		u.Disabled = nil
		if u.Enabled == nil {
			u.Enabled = new(BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Enabled != nil:
		return apijson.UnmarshalComputed(raw, u.Enabled)
	case u.Disabled != nil:
		return apijson.UnmarshalComputed(raw, u.Disabled)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001SubagentsDataSourceModel](state)
	switch {
	case u.Enabled != nil:
		return apijson.MarshalVariant(u.Enabled, prior, "Enabled", update, "type", "enabled")
	case u.Disabled != nil:
		return apijson.MarshalVariant(u.Disabled, prior, "Disabled", update, "type", "disabled")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "enabled":
		u.Disabled = nil
		if u.Enabled == nil {
			u.Enabled = new(BetaAgentMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Enabled != nil:
		return apijson.UnmarshalComputed(raw, u.Enabled)
	case u.Disabled != nil:
		return apijson.UnmarshalComputed(raw, u.Disabled)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModel](state)
	switch {
	case u.Enabled != nil:
		return apijson.MarshalVariant(u.Enabled, prior, "Enabled", update, "type", "enabled")
	case u.Disabled != nil:
		return apijson.MarshalVariant(u.Disabled, prior, "Disabled", update, "type", "disabled")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "enabled":
		u.Disabled = nil
		if u.Enabled == nil {
			u.Enabled = new(BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Enabled != nil:
		return apijson.UnmarshalComputed(raw, u.Enabled)
	case u.Disabled != nil:
		return apijson.UnmarshalComputed(raw, u.Disabled)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001WorkflowsDataSourceModel](state)
	switch {
	case u.Enabled != nil:
		return apijson.MarshalVariant(u.Enabled, prior, "Enabled", update, "type", "enabled")
	case u.Disabled != nil:
		return apijson.MarshalVariant(u.Disabled, prior, "Disabled", update, "type", "disabled")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "enabled":
		u.Disabled = nil
		if u.Enabled == nil {
			u.Enabled = new(BetaAgentMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Enabled != nil:
		return apijson.UnmarshalComputed(raw, u.Enabled)
	case u.Disabled != nil:
		return apijson.UnmarshalComputed(raw, u.Disabled)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModel](state)
	switch {
	case u.Enabled != nil:
		return apijson.MarshalVariant(u.Enabled, prior, "Enabled", update, "type", "enabled")
	case u.Disabled != nil:
		return apijson.MarshalVariant(u.Disabled, prior, "Disabled", update, "type", "disabled")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentSkillsDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "anthropic":
		u.Custom = nil
		if u.Anthropic == nil {
			u.Anthropic = new(BetaAgentSkillsDataSourceModelAnthropic)
		}
		return apijson.Unmarshal(raw, u.Anthropic)
	case "custom":
		u.Anthropic = nil
		if u.Custom == nil {
			u.Custom = new(BetaAgentSkillsDataSourceModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.Anthropic = nil
		u.Custom = nil
	}
	return nil
}

func (u *BetaAgentSkillsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Anthropic != nil:
		return apijson.UnmarshalComputed(raw, u.Anthropic)
	case u.Custom != nil:
		return apijson.UnmarshalComputed(raw, u.Custom)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentSkillsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentSkillsDataSourceModel](state)
	switch {
	case u.Anthropic != nil:
		return apijson.MarshalVariant(u.Anthropic, prior, "Anthropic", update, "type", "anthropic")
	case u.Custom != nil:
		return apijson.MarshalVariant(u.Custom, prior, "Custom", update, "type", "custom")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentToolsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
		if u.AgentToolset20260401 == nil {
			u.AgentToolset20260401 = new(BetaAgentToolsDataSourceModelAgentToolset20260401)
		}
		return apijson.Unmarshal(raw, u.AgentToolset20260401)
	case "mcp_toolset":
		u.AgentToolset20260401 = nil
		u.Custom = nil
		if u.MCPToolset == nil {
			u.MCPToolset = new(BetaAgentToolsDataSourceModelMCPToolset)
		}
		return apijson.Unmarshal(raw, u.MCPToolset)
	case "custom":
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		if u.Custom == nil {
			u.Custom = new(BetaAgentToolsDataSourceModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.Custom = nil
	}
	return nil
}

func (u *BetaAgentToolsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentToolsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsDataSourceModel](state)
	switch {
	case u.AgentToolset20260401 != nil:
		return apijson.MarshalVariant(u.AgentToolset20260401, prior, "AgentToolset20260401", update, "type", "agent_toolset_20260401")
	case u.MCPToolset != nil:
		return apijson.MarshalVariant(u.MCPToolset, prior, "MCPToolset", update, "type", "mcp_toolset")
	case u.Custom != nil:
		return apijson.MarshalVariant(u.Custom, prior, "Custom", update, "type", "custom")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Bash = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelBash)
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
			u.Edit = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelEdit)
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
			u.Read = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelRead)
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
			u.Write = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWrite)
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
			u.Glob = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelGlob)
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
			u.Grep = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelGrep)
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
			u.WebFetch = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWebFetch)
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
			u.WebSearch = new(BetaAgentToolsAgentToolset20260401ConfigsDataSourceModelWebSearch)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		if u.None == nil {
			u.None = new(BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	default:
		u.All = nil
		u.None = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsMCPToolsetConfigsPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentToolsCustomPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentToolsCustomPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentToolsCustomPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentToolsCustomPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentToolsCustomPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentToolsCustomPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentToolsCustomPermissionPolicyDataSourceModel](state)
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

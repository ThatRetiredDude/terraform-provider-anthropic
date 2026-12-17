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

type BetaAgentsDataListDataSourceEnvelope struct {
	Data customfield.NestedObjectList[BetaAgentsItemsDataSourceModel] `json:"data,computed"`
}

type BetaAgentsDataSourceModel struct {
	CreatedAtGte    timetypes.RFC3339                                            `tfsdk:"created_at_gte" query:"created_at[gte],optional" format:"date-time"`
	CreatedAtLte    timetypes.RFC3339                                            `tfsdk:"created_at_lte" query:"created_at[lte],optional" format:"date-time"`
	IncludeArchived types.Bool                                                   `tfsdk:"include_archived" query:"include_archived,optional"`
	Betas           customfield.List[types.String]                               `tfsdk:"betas" header:"anthropic-beta,optional"`
	MaxItems        types.Int64                                                  `tfsdk:"max_items"`
	Items           customfield.NestedObjectList[BetaAgentsItemsDataSourceModel] `tfsdk:"items"`
}

func (m *BetaAgentsDataSourceModel) toListParams(_ context.Context) (params anthropic.BetaAgentListParams, diags diag.Diagnostics) {
	params = anthropic.BetaAgentListParams{
		Betas: customfield.Strings(m.Betas),
	}

	if !m.CreatedAtGte.IsNull() {
		mCreatedAtGte, errs := m.CreatedAtGte.ValueRFC3339Time()
		diags.Append(errs...)
		params.CreatedAtGte = param.NewOpt(mCreatedAtGte)
	}
	if !m.CreatedAtLte.IsNull() {
		mCreatedAtLte, errs := m.CreatedAtLte.ValueRFC3339Time()
		diags.Append(errs...)
		params.CreatedAtLte = param.NewOpt(mCreatedAtLte)
	}
	if !m.IncludeArchived.IsNull() {
		params.IncludeArchived = param.NewOpt(m.IncludeArchived.ValueBool())
	}

	return
}

type BetaAgentsItemsDataSourceModel struct {
	ID                types.String                                                         `tfsdk:"id" json:"id,computed"`
	ArchivedAt        timetypes.RFC3339                                                    `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt         timetypes.RFC3339                                                    `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Description       types.String                                                         `tfsdk:"description" json:"description,computed"`
	ExecutionIdentity customfield.NestedObject[BetaAgentsExecutionIdentityDataSourceModel] `tfsdk:"execution_identity" json:"execution_identity,computed"`
	MCPServers        customfield.NestedObjectList[BetaAgentsMCPServersDataSourceModel]    `tfsdk:"mcp_servers" json:"mcp_servers,computed"`
	Metadata          customfield.Map[types.String]                                        `tfsdk:"metadata" json:"metadata,computed"`
	Model             customfield.NestedObject[BetaAgentsModelDataSourceModel]             `tfsdk:"model" json:"model,computed"`
	Multiagent        customfield.NestedObject[BetaAgentsMultiagentDataSourceModel]        `tfsdk:"multiagent" json:"multiagent,computed"`
	Name              types.String                                                         `tfsdk:"name" json:"name,computed"`
	Skills            customfield.NestedObjectList[BetaAgentsSkillsDataSourceModel]        `tfsdk:"skills" json:"skills,computed"`
	System            types.String                                                         `tfsdk:"system" json:"system,computed"`
	Tools             customfield.NestedObjectList[BetaAgentsToolsDataSourceModel]         `tfsdk:"tools" json:"tools,computed"`
	UpdatedAt         timetypes.RFC3339                                                    `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	Version           types.Int64                                                          `tfsdk:"version" json:"version,computed,force_encode,encode_state_for_unknown"`
}

type BetaAgentsExecutionIdentityDataSourceModel struct {
	AWSRole        *BetaAgentsExecutionIdentityDataSourceModelAWSRole        `tfsdk:"aws_role" json:"aws_role,computed"`
	ServiceAccount *BetaAgentsExecutionIdentityDataSourceModelServiceAccount `tfsdk:"service_account" json:"service_account,computed"`
}

type BetaAgentsExecutionIdentityDataSourceModelAWSRole struct {
	RoleARN types.String `tfsdk:"role_arn" json:"role_arn,computed"`
}

type BetaAgentsExecutionIdentityDataSourceModelServiceAccount struct {
}

type BetaAgentsMCPServersDataSourceModel struct {
	URL *BetaAgentsMCPServersDataSourceModelURL `tfsdk:"url" json:"url,computed"`
}

type BetaAgentsMCPServersDataSourceModelURL struct {
	Name   types.String                                                           `tfsdk:"name" json:"name,computed"`
	Skills customfield.NestedObject[BetaAgentsMCPServersURLSkillsDataSourceModel] `tfsdk:"skills" json:"skills,computed"`
	URL    types.String                                                           `tfsdk:"url" json:"url,computed,sensitive"`
}

type BetaAgentsMCPServersURLSkillsDataSourceModel struct {
	Enabled  *BetaAgentsMCPServersURLSkillsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentsMCPServersURLSkillsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentsMCPServersURLSkillsDataSourceModelEnabled struct {
	DefaultConfig customfield.NestedObject[BetaAgentsMCPServersURLSkillsEnabledDefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
}

type BetaAgentsMCPServersURLSkillsEnabledDefaultConfigDataSourceModel struct {
	PermissionPolicy customfield.NestedObject[BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AskOnce     *BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAskOnce     `tfsdk:"ask_once" json:"ask_once,computed"`
	Auto        *BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAskOnce struct {
}

type BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentsMCPServersURLSkillsDataSourceModelDisabled struct {
}

type BetaAgentsModelDataSourceModel struct {
	ID           types.String                                                   `tfsdk:"id" json:"id,computed"`
	Effort       customfield.NestedObject[BetaAgentsModelEffortDataSourceModel] `tfsdk:"effort" json:"effort,computed"`
	InferenceGeo types.String                                                   `tfsdk:"inference_geo" json:"inference_geo,computed"`
	Speed        types.String                                                   `tfsdk:"speed" json:"speed,computed"`
}

type BetaAgentsModelEffortDataSourceModel struct {
	Low    *BetaAgentsModelEffortDataSourceModelLow    `tfsdk:"low" json:"low,computed"`
	Medium *BetaAgentsModelEffortDataSourceModelMedium `tfsdk:"medium" json:"medium,computed"`
	High   *BetaAgentsModelEffortDataSourceModelHigh   `tfsdk:"high" json:"high,computed"`
	Xhigh  *BetaAgentsModelEffortDataSourceModelXhigh  `tfsdk:"xhigh" json:"xhigh,computed"`
	Max    *BetaAgentsModelEffortDataSourceModelMax    `tfsdk:"max" json:"max,computed"`
}

type BetaAgentsModelEffortDataSourceModelLow struct {
}

type BetaAgentsModelEffortDataSourceModelMedium struct {
}

type BetaAgentsModelEffortDataSourceModelHigh struct {
}

type BetaAgentsModelEffortDataSourceModelXhigh struct {
}

type BetaAgentsModelEffortDataSourceModelMax struct {
}

type BetaAgentsMultiagentDataSourceModel struct {
	Coordinator        *BetaAgentsMultiagentDataSourceModelCoordinator        `tfsdk:"coordinator" json:"coordinator,computed"`
	Multiagent20261001 *BetaAgentsMultiagentDataSourceModelMultiagent20261001 `tfsdk:"multiagent_20261001" json:"multiagent_20261001,computed"`
}

type BetaAgentsMultiagentDataSourceModelCoordinator struct {
	Agents customfield.NestedObjectList[BetaAgentsMultiagentCoordinatorAgentsDataSourceModel] `tfsdk:"agents" json:"agents,computed"`
}

type BetaAgentsMultiagentCoordinatorAgentsDataSourceModel struct {
	Agent   *BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAgent   `tfsdk:"agent" json:"agent,computed"`
	Advisor *BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAdvisor `tfsdk:"advisor" json:"advisor,computed"`
}

type BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAgent struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAdvisor struct {
	Model types.String `tfsdk:"model" json:"model,computed"`
}

type BetaAgentsMultiagentDataSourceModelMultiagent20261001 struct {
	Advisor   customfield.NestedObject[BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel]   `tfsdk:"advisor" json:"advisor,computed"`
	Subagents customfield.NestedObject[BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel] `tfsdk:"subagents" json:"subagents,computed"`
	Workflows customfield.NestedObject[BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel] `tfsdk:"workflows" json:"workflows,computed"`
}

type BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel struct {
	Enabled  *BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelEnabled struct {
	Model types.String `tfsdk:"model" json:"model,computed"`
}

type BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelDisabled struct {
}

type BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel struct {
	Enabled  *BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelEnabled struct {
	InlineAgents     customfield.NestedObject[BetaAgentsMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModel]         `tfsdk:"inline_agents" json:"inline_agents,computed"`
	PredefinedAgents customfield.NestedObjectList[BetaAgentsMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsDataSourceModel] `tfsdk:"predefined_agents" json:"predefined_agents,computed"`
}

type BetaAgentsMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModel struct {
	Enabled  *BetaAgentsMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentsMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentsMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModelEnabled struct {
}

type BetaAgentsMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModelDisabled struct {
}

type BetaAgentsMultiagentMultiagent20261001SubagentsEnabledPredefinedAgentsDataSourceModel struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelDisabled struct {
}

type BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel struct {
	Enabled  *BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled struct {
	InlineAgents     customfield.NestedObject[BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModel]         `tfsdk:"inline_agents" json:"inline_agents,computed"`
	PredefinedAgents customfield.NestedObjectList[BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsDataSourceModel] `tfsdk:"predefined_agents" json:"predefined_agents,computed"`
}

type BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModel struct {
	Enabled  *BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModelEnabled  `tfsdk:"enabled" json:"enabled,computed"`
	Disabled *BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModelDisabled `tfsdk:"disabled" json:"disabled,computed"`
}

type BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModelEnabled struct {
}

type BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModelDisabled struct {
}

type BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledPredefinedAgentsDataSourceModel struct {
	ID      types.String `tfsdk:"id" json:"id,computed"`
	Version types.Int64  `tfsdk:"version" json:"version,computed"`
}

type BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled struct {
}

type BetaAgentsSkillsDataSourceModel struct {
	Anthropic *BetaAgentsSkillsDataSourceModelAnthropic `tfsdk:"anthropic" json:"anthropic,computed"`
	Custom    *BetaAgentsSkillsDataSourceModelCustom    `tfsdk:"custom" json:"custom,computed"`
}

type BetaAgentsSkillsDataSourceModelAnthropic struct {
	SkillID types.String `tfsdk:"skill_id" json:"skill_id,computed"`
	Version types.String `tfsdk:"version" json:"version,computed"`
}

type BetaAgentsSkillsDataSourceModelCustom struct {
	SkillID types.String `tfsdk:"skill_id" json:"skill_id,computed"`
	Version types.String `tfsdk:"version" json:"version,computed"`
}

type BetaAgentsToolsDataSourceModel struct {
	AgentToolset20260401 *BetaAgentsToolsDataSourceModelAgentToolset20260401 `tfsdk:"agent_toolset_20260401" json:"agent_toolset_20260401,computed"`
	MCPToolset           *BetaAgentsToolsDataSourceModelMCPToolset           `tfsdk:"mcp_toolset" json:"mcp_toolset,computed"`
	Custom               *BetaAgentsToolsDataSourceModelCustom               `tfsdk:"custom" json:"custom,computed"`
}

type BetaAgentsToolsDataSourceModelAgentToolset20260401 struct {
	Configs       customfield.NestedObjectList[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel]   `tfsdk:"configs" json:"configs,computed"`
	DefaultConfig customfield.NestedObject[BetaAgentsToolsAgentToolset20260401DefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel struct {
	Bash      *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelBash      `tfsdk:"bash" json:"bash,computed"`
	Edit      *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelEdit      `tfsdk:"edit" json:"edit,computed"`
	Read      *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelRead      `tfsdk:"read" json:"read,computed"`
	Write     *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWrite     `tfsdk:"write" json:"write,computed"`
	Glob      *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGlob      `tfsdk:"glob" json:"glob,computed"`
	Grep      *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGrep      `tfsdk:"grep" json:"grep,computed"`
	WebFetch  *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebFetch  `tfsdk:"web_fetch" json:"web_fetch,computed"`
	WebSearch *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebSearch `tfsdk:"web_search" json:"web_search,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelBash struct {
	Enabled          types.Bool                                                                                              `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelEdit struct {
	Enabled          types.Bool                                                                                              `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelRead struct {
	Enabled          types.Bool                                                                                              `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWrite struct {
	Enabled          types.Bool                                                                                               `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGlob struct {
	Enabled          types.Bool                                                                                              `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGrep struct {
	Enabled          types.Bool                                                                                              `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebFetch struct {
	Enabled          types.Bool                                                                                                  `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
	URLSources       customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesDataSourceModel]       `tfsdk:"url_sources" json:"url_sources,computed"`
	AllowedDomains   customfield.List[customfield.DomainString]                                                                  `tfsdk:"allowed_domains" json:"allowed_domains,computed"`
	BlockedDomains   customfield.List[customfield.DomainString]                                                                  `tfsdk:"blocked_domains" json:"blocked_domains,computed"`
	MaxContentTokens types.Int64                                                                                                 `tfsdk:"max_content_tokens" json:"max_content_tokens,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesDataSourceModel struct {
	ClientToolResults customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel] `tfsdk:"client_tool_results" json:"client_tool_results,computed"`
	ServerToolResults customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel] `tfsdk:"server_tool_results" json:"server_tool_results,computed"`
	UserInput         customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel]         `tfsdk:"user_input" json:"user_input,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel struct {
	All    *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll    `tfsdk:"all" json:"all,computed"`
	None   *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone   `tfsdk:"none" json:"none,computed"`
	Only   *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly   `tfsdk:"only" json:"only,computed"`
	Except *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept `tfsdk:"except" json:"except,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly struct {
	Tools customfield.NestedObjectList[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsOnlyToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept struct {
	Tools customfield.NestedObjectList[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsExceptToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel struct {
	All    *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll    `tfsdk:"all" json:"all,computed"`
	None   *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone   `tfsdk:"none" json:"none,computed"`
	Only   *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly   `tfsdk:"only" json:"only,computed"`
	Except *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept `tfsdk:"except" json:"except,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly struct {
	Tools customfield.NestedObjectList[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsOnlyToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept struct {
	Tools customfield.NestedObjectList[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsDataSourceModel] `tfsdk:"tools" json:"tools,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsExceptToolsDataSourceModel struct {
	Name types.String `tfsdk:"name" json:"name,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel struct {
	All  *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelAll  `tfsdk:"all" json:"all,computed"`
	None *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelNone `tfsdk:"none" json:"none,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelAll struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelNone struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebSearch struct {
	Enabled          types.Bool                                                                                                   `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
	AllowedDomains   customfield.List[customfield.DomainString]                                                                   `tfsdk:"allowed_domains" json:"allowed_domains,computed"`
	BlockedDomains   customfield.List[customfield.DomainString]                                                                   `tfsdk:"blocked_domains" json:"blocked_domains,computed"`
	UserLocation     customfield.NestedObject[BetaAgentsToolsAgentToolset20260401ConfigsWebSearchUserLocationDataSourceModel]     `tfsdk:"user_location" json:"user_location,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentsToolsAgentToolset20260401ConfigsWebSearchUserLocationDataSourceModel struct {
	City     types.String `tfsdk:"city" json:"city,computed"`
	Country  types.String `tfsdk:"country" json:"country,computed"`
	Region   types.String `tfsdk:"region" json:"region,computed"`
	Timezone types.String `tfsdk:"timezone" json:"timezone,computed"`
}

type BetaAgentsToolsAgentToolset20260401DefaultConfigDataSourceModel struct {
	Enabled          types.Bool                                                                                                `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentsToolsDataSourceModelMCPToolset struct {
	Configs       customfield.NestedObjectList[BetaAgentsToolsMCPToolsetConfigsDataSourceModel]   `tfsdk:"configs" json:"configs,computed"`
	DefaultConfig customfield.NestedObject[BetaAgentsToolsMCPToolsetDefaultConfigDataSourceModel] `tfsdk:"default_config" json:"default_config,computed"`
	MCPServerName types.String                                                                    `tfsdk:"mcp_server_name" json:"mcp_server_name,computed"`
}

type BetaAgentsToolsMCPToolsetConfigsDataSourceModel struct {
	Enabled          types.Bool                                                                                `tfsdk:"enabled" json:"enabled,computed"`
	Name             types.String                                                                              `tfsdk:"name" json:"name,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentsToolsMCPToolsetDefaultConfigDataSourceModel struct {
	Enabled          types.Bool                                                                                      `tfsdk:"enabled" json:"enabled,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAuto struct {
}

type BetaAgentsToolsDataSourceModelCustom struct {
	Description      types.String                                                                   `tfsdk:"description" json:"description,computed"`
	InputSchema      jsontypes.Normalized                                                           `tfsdk:"input_schema" json:"input_schema,computed"`
	Name             types.String                                                                   `tfsdk:"name" json:"name,computed"`
	PermissionPolicy customfield.NestedObject[BetaAgentsToolsCustomPermissionPolicyDataSourceModel] `tfsdk:"permission_policy" json:"permission_policy,computed"`
}

type BetaAgentsToolsCustomPermissionPolicyDataSourceModel struct {
	AlwaysAllow *BetaAgentsToolsCustomPermissionPolicyDataSourceModelAlwaysAllow `tfsdk:"always_allow" json:"always_allow,computed"`
	AlwaysAsk   *BetaAgentsToolsCustomPermissionPolicyDataSourceModelAlwaysAsk   `tfsdk:"always_ask" json:"always_ask,computed"`
	Auto        *BetaAgentsToolsCustomPermissionPolicyDataSourceModelAuto        `tfsdk:"auto" json:"auto,computed"`
}

type BetaAgentsToolsCustomPermissionPolicyDataSourceModelAlwaysAllow struct {
}

type BetaAgentsToolsCustomPermissionPolicyDataSourceModelAlwaysAsk struct {
}

type BetaAgentsToolsCustomPermissionPolicyDataSourceModelAuto struct {
}

func (u *BetaAgentsExecutionIdentityDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AWSRole = new(BetaAgentsExecutionIdentityDataSourceModelAWSRole)
		}
		return apijson.Unmarshal(raw, u.AWSRole)
	case "service_account":
		u.AWSRole = nil
		if u.ServiceAccount == nil {
			u.ServiceAccount = new(BetaAgentsExecutionIdentityDataSourceModelServiceAccount)
		}
		return apijson.Unmarshal(raw, u.ServiceAccount)
	default:
		u.AWSRole = nil
		u.ServiceAccount = nil
	}
	return nil
}

func (u *BetaAgentsExecutionIdentityDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsExecutionIdentityDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsExecutionIdentityDataSourceModel](state)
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

func (u *BetaAgentsMCPServersDataSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "url":

		if u.URL == nil {
			u.URL = new(BetaAgentsMCPServersDataSourceModelURL)
		}
		return apijson.Unmarshal(raw, u.URL)
	default:
		u.URL = nil
	}
	return nil
}

func (u *BetaAgentsMCPServersDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.URL != nil:
		return apijson.UnmarshalComputed(raw, u.URL)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaAgentsMCPServersDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMCPServersDataSourceModel](state)
	switch {
	case u.URL != nil:
		return apijson.MarshalVariant(u.URL, prior, "URL", update, "type", "url")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaAgentsMCPServersURLSkillsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaAgentsMCPServersURLSkillsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentsMCPServersURLSkillsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentsMCPServersURLSkillsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMCPServersURLSkillsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMCPServersURLSkillsDataSourceModel](state)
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

func (u *BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "ask_once":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AskOnce == nil {
			u.AskOnce = new(BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAskOnce)
		}
		return apijson.Unmarshal(raw, u.AskOnce)
	case "auto":
		u.AlwaysAllow = nil
		u.AskOnce = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AskOnce = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMCPServersURLSkillsEnabledDefaultConfigPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentsModelEffortDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Low = new(BetaAgentsModelEffortDataSourceModelLow)
		}
		return apijson.Unmarshal(raw, u.Low)
	case "medium":
		u.Low = nil
		u.High = nil
		u.Xhigh = nil
		u.Max = nil
		if u.Medium == nil {
			u.Medium = new(BetaAgentsModelEffortDataSourceModelMedium)
		}
		return apijson.Unmarshal(raw, u.Medium)
	case "high":
		u.Low = nil
		u.Medium = nil
		u.Xhigh = nil
		u.Max = nil
		if u.High == nil {
			u.High = new(BetaAgentsModelEffortDataSourceModelHigh)
		}
		return apijson.Unmarshal(raw, u.High)
	case "xhigh":
		u.Low = nil
		u.Medium = nil
		u.High = nil
		u.Max = nil
		if u.Xhigh == nil {
			u.Xhigh = new(BetaAgentsModelEffortDataSourceModelXhigh)
		}
		return apijson.Unmarshal(raw, u.Xhigh)
	case "max":
		u.Low = nil
		u.Medium = nil
		u.High = nil
		u.Xhigh = nil
		if u.Max == nil {
			u.Max = new(BetaAgentsModelEffortDataSourceModelMax)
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

func (u *BetaAgentsModelEffortDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsModelEffortDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsModelEffortDataSourceModel](state)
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

func (u *BetaAgentsMultiagentDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Coordinator = new(BetaAgentsMultiagentDataSourceModelCoordinator)
		}
		return apijson.Unmarshal(raw, u.Coordinator)
	case "multiagent_20261001":
		u.Coordinator = nil
		if u.Multiagent20261001 == nil {
			u.Multiagent20261001 = new(BetaAgentsMultiagentDataSourceModelMultiagent20261001)
		}
		return apijson.Unmarshal(raw, u.Multiagent20261001)
	default:
		u.Coordinator = nil
		u.Multiagent20261001 = nil
	}
	return nil
}

func (u *BetaAgentsMultiagentDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMultiagentDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMultiagentDataSourceModel](state)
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

func (u *BetaAgentsMultiagentCoordinatorAgentsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Agent = new(BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAgent)
		}
		return apijson.Unmarshal(raw, u.Agent)
	case "advisor":
		u.Agent = nil
		if u.Advisor == nil {
			u.Advisor = new(BetaAgentsMultiagentCoordinatorAgentsDataSourceModelAdvisor)
		}
		return apijson.Unmarshal(raw, u.Advisor)
	default:
		u.Agent = nil
		u.Advisor = nil
	}
	return nil
}

func (u *BetaAgentsMultiagentCoordinatorAgentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMultiagentCoordinatorAgentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMultiagentCoordinatorAgentsDataSourceModel](state)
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

func (u *BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMultiagentMultiagent20261001AdvisorDataSourceModel](state)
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

func (u *BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMultiagentMultiagent20261001SubagentsDataSourceModel](state)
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

func (u *BetaAgentsMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaAgentsMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentsMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentsMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMultiagentMultiagent20261001SubagentsEnabledInlineAgentsDataSourceModel](state)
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

func (u *BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMultiagentMultiagent20261001WorkflowsDataSourceModel](state)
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

func (u *BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsMultiagentMultiagent20261001WorkflowsEnabledInlineAgentsDataSourceModel](state)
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

func (u *BetaAgentsSkillsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Anthropic = new(BetaAgentsSkillsDataSourceModelAnthropic)
		}
		return apijson.Unmarshal(raw, u.Anthropic)
	case "custom":
		u.Anthropic = nil
		if u.Custom == nil {
			u.Custom = new(BetaAgentsSkillsDataSourceModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.Anthropic = nil
		u.Custom = nil
	}
	return nil
}

func (u *BetaAgentsSkillsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsSkillsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsSkillsDataSourceModel](state)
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

func (u *BetaAgentsToolsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AgentToolset20260401 = new(BetaAgentsToolsDataSourceModelAgentToolset20260401)
		}
		return apijson.Unmarshal(raw, u.AgentToolset20260401)
	case "mcp_toolset":
		u.AgentToolset20260401 = nil
		u.Custom = nil
		if u.MCPToolset == nil {
			u.MCPToolset = new(BetaAgentsToolsDataSourceModelMCPToolset)
		}
		return apijson.Unmarshal(raw, u.MCPToolset)
	case "custom":
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		if u.Custom == nil {
			u.Custom = new(BetaAgentsToolsDataSourceModelCustom)
		}
		return apijson.Unmarshal(raw, u.Custom)
	default:
		u.AgentToolset20260401 = nil
		u.MCPToolset = nil
		u.Custom = nil
	}
	return nil
}

func (u *BetaAgentsToolsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.Bash = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelBash)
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
			u.Edit = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelEdit)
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
			u.Read = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelRead)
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
			u.Write = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWrite)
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
			u.Glob = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGlob)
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
			u.Grep = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelGrep)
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
			u.WebFetch = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebFetch)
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
			u.WebSearch = new(BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModelWebSearch)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsBashPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsEditPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsReadPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsWritePermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsGlobPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsGrepPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModelExcept)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesClientToolResultsDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		u.Only = nil
		u.Except = nil
		if u.None == nil {
			u.None = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	case "only":
		u.All = nil
		u.None = nil
		u.Except = nil
		if u.Only == nil {
			u.Only = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelOnly)
		}
		return apijson.Unmarshal(raw, u.Only)
	case "except":
		u.All = nil
		u.None = nil
		u.Only = nil
		if u.Except == nil {
			u.Except = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModelExcept)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesServerToolResultsDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.All = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelAll)
		}
		return apijson.Unmarshal(raw, u.All)
	case "none":
		u.All = nil
		if u.None == nil {
			u.None = new(BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModelNone)
		}
		return apijson.Unmarshal(raw, u.None)
	default:
		u.All = nil
		u.None = nil
	}
	return nil
}

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsWebFetchURLSourcesUserInputDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401ConfigsWebSearchPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsAgentToolset20260401DefaultConfigPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsMCPToolsetConfigsPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsMCPToolsetDefaultConfigPermissionPolicyDataSourceModel](state)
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

func (u *BetaAgentsToolsCustomPermissionPolicyDataSourceModel) UnmarshalJSON(raw []byte) error {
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
			u.AlwaysAllow = new(BetaAgentsToolsCustomPermissionPolicyDataSourceModelAlwaysAllow)
		}
		return apijson.Unmarshal(raw, u.AlwaysAllow)
	case "always_ask":
		u.AlwaysAllow = nil
		u.Auto = nil
		if u.AlwaysAsk == nil {
			u.AlwaysAsk = new(BetaAgentsToolsCustomPermissionPolicyDataSourceModelAlwaysAsk)
		}
		return apijson.Unmarshal(raw, u.AlwaysAsk)
	case "auto":
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		if u.Auto == nil {
			u.Auto = new(BetaAgentsToolsCustomPermissionPolicyDataSourceModelAuto)
		}
		return apijson.Unmarshal(raw, u.Auto)
	default:
		u.AlwaysAllow = nil
		u.AlwaysAsk = nil
		u.Auto = nil
	}
	return nil
}

func (u *BetaAgentsToolsCustomPermissionPolicyDataSourceModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaAgentsToolsCustomPermissionPolicyDataSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaAgentsToolsCustomPermissionPolicyDataSourceModel](state)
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

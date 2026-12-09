// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_deployment

import (
	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tidwall/gjson"
)

type BetaDeploymentModel struct {
	ID            types.String                                               `tfsdk:"id" json:"id,computed"`
	EnvironmentID types.String                                               `tfsdk:"environment_id" json:"environment_id,required"`
	Name          types.String                                               `tfsdk:"name" json:"name,required"`
	Agent         *BetaDeploymentAgentModel                                  `tfsdk:"agent" json:"agent,required"`
	InitialEvents *[]*BetaDeploymentInitialEventsModel                       `tfsdk:"initial_events" json:"initial_events,required"`
	Description   types.String                                               `tfsdk:"description" json:"description,optional"`
	Metadata      customfield.Map[types.String]                              `tfsdk:"metadata" json:"metadata,optional"`
	VaultIDs      customfield.List[types.String]                             `tfsdk:"vault_ids" json:"vault_ids,optional"`
	Budget        *BetaDeploymentBudgetModel                                 `tfsdk:"budget" json:"budget,optional"`
	Resources     customfield.NestedObjectList[BetaDeploymentResourcesModel] `tfsdk:"resources" json:"resources,optional"`
	Schedule      *BetaDeploymentScheduleModel                               `tfsdk:"schedule" json:"schedule,optional"`
	AsyncTools    customfield.NestedObject[BetaDeploymentAsyncToolsModel]    `tfsdk:"async_tools" json:"async_tools,computed_optional"`
	Betas         customfield.List[types.String]                             `tfsdk:"betas" header:"anthropic-beta,optional"`
	ArchivedAt    timetypes.RFC3339                                          `tfsdk:"archived_at" json:"archived_at,computed" format:"date-time"`
	CreatedAt     timetypes.RFC3339                                          `tfsdk:"created_at" json:"created_at,computed" format:"date-time"`
	Status        types.String                                               `tfsdk:"status" json:"status,computed"`
	UpdatedAt     timetypes.RFC3339                                          `tfsdk:"updated_at" json:"updated_at,computed" format:"date-time"`
	PausedReason  customfield.NestedObject[BetaDeploymentPausedReasonModel]  `tfsdk:"paused_reason" json:"paused_reason,computed"`
}

func (m BetaDeploymentModel) MarshalJSON() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m BetaDeploymentModel) MarshalJSONForUpdate(state BetaDeploymentModel) (data []byte, err error) {
	return apijson.MarshalForUpdate(m, state)
}

type BetaDeploymentAgentModel struct {
	Agent *BetaDeploymentAgentModelAgent `tfsdk:"agent" json:"agent,required"`
}

type BetaDeploymentAgentModelAgent struct {
	ID      types.String `tfsdk:"id" json:"id,optional"`
	Version types.Int64  `tfsdk:"version" json:"version,computed_optional"`
}

type BetaDeploymentInitialEventsModel struct {
	UserMessage       *BetaDeploymentInitialEventsModelUserMessage       `tfsdk:"user_message" json:"user_message,optional"`
	UserDefineOutcome *BetaDeploymentInitialEventsModelUserDefineOutcome `tfsdk:"user_define_outcome" json:"user_define_outcome,optional"`
	SystemMessage     *BetaDeploymentInitialEventsModelSystemMessage     `tfsdk:"system_message" json:"system_message,optional"`
}

type BetaDeploymentInitialEventsModelUserMessage struct {
	Content customfield.NestedObjectList[BetaDeploymentInitialEventsUserMessageContentModel] `tfsdk:"content" json:"content,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentModel struct {
	Text     *BetaDeploymentInitialEventsUserMessageContentModelText     `tfsdk:"text" json:"text,optional"`
	Image    *BetaDeploymentInitialEventsUserMessageContentModelImage    `tfsdk:"image" json:"image,optional"`
	Document *BetaDeploymentInitialEventsUserMessageContentModelDocument `tfsdk:"document" json:"document,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentModelText struct {
	Text types.String `tfsdk:"text" json:"text,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentModelImage struct {
	Source *BetaDeploymentInitialEventsUserMessageContentImageSourceModel `tfsdk:"source" json:"source,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentImageSourceModel struct {
	Base64 *BetaDeploymentInitialEventsUserMessageContentImageSourceModelBase64 `tfsdk:"base64" json:"base64,optional"`
	URL    *BetaDeploymentInitialEventsUserMessageContentImageSourceModelURL    `tfsdk:"url" json:"url,optional"`
	File   *BetaDeploymentInitialEventsUserMessageContentImageSourceModelFile   `tfsdk:"file" json:"file,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentImageSourceModelBase64 struct {
	Data      types.String `tfsdk:"data" json:"data,optional"`
	MediaType types.String `tfsdk:"media_type" json:"media_type,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentImageSourceModelURL struct {
	URL types.String `tfsdk:"url" json:"url,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentImageSourceModelFile struct {
	FileID types.String `tfsdk:"file_id" json:"file_id,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentModelDocument struct {
	Source  *BetaDeploymentInitialEventsUserMessageContentDocumentSourceModel `tfsdk:"source" json:"source,optional"`
	Context types.String                                                      `tfsdk:"context" json:"context,optional"`
	Title   types.String                                                      `tfsdk:"title" json:"title,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentDocumentSourceModel struct {
	Base64 *BetaDeploymentInitialEventsUserMessageContentDocumentSourceModelBase64 `tfsdk:"base64" json:"base64,optional"`
	Text   *BetaDeploymentInitialEventsUserMessageContentDocumentSourceModelText   `tfsdk:"text" json:"text,optional"`
	URL    *BetaDeploymentInitialEventsUserMessageContentDocumentSourceModelURL    `tfsdk:"url" json:"url,optional"`
	File   *BetaDeploymentInitialEventsUserMessageContentDocumentSourceModelFile   `tfsdk:"file" json:"file,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentDocumentSourceModelBase64 struct {
	Data      types.String `tfsdk:"data" json:"data,optional"`
	MediaType types.String `tfsdk:"media_type" json:"media_type,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentDocumentSourceModelText struct {
	Data types.String `tfsdk:"data" json:"data,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentDocumentSourceModelURL struct {
	URL types.String `tfsdk:"url" json:"url,optional"`
}

type BetaDeploymentInitialEventsUserMessageContentDocumentSourceModelFile struct {
	FileID types.String `tfsdk:"file_id" json:"file_id,optional"`
}

type BetaDeploymentInitialEventsModelUserDefineOutcome struct {
	Description   types.String                                             `tfsdk:"description" json:"description,optional"`
	Rubric        *BetaDeploymentInitialEventsUserDefineOutcomeRubricModel `tfsdk:"rubric" json:"rubric,optional"`
	MaxIterations types.Int64                                              `tfsdk:"max_iterations" json:"max_iterations,optional"`
}

type BetaDeploymentInitialEventsUserDefineOutcomeRubricModel struct {
	File *BetaDeploymentInitialEventsUserDefineOutcomeRubricModelFile `tfsdk:"file" json:"file,optional"`
	Text *BetaDeploymentInitialEventsUserDefineOutcomeRubricModelText `tfsdk:"text" json:"text,optional"`
}

type BetaDeploymentInitialEventsUserDefineOutcomeRubricModelFile struct {
	FileID types.String `tfsdk:"file_id" json:"file_id,optional"`
}

type BetaDeploymentInitialEventsUserDefineOutcomeRubricModelText struct {
	Content types.String `tfsdk:"content" json:"content,optional"`
}

type BetaDeploymentInitialEventsModelSystemMessage struct {
	Content customfield.NestedObjectList[BetaDeploymentInitialEventsSystemMessageContentModel] `tfsdk:"content" json:"content,optional"`
}

type BetaDeploymentInitialEventsSystemMessageContentModel struct {
	Text *BetaDeploymentInitialEventsSystemMessageContentModelText `tfsdk:"text" json:"text,required"`
}

type BetaDeploymentInitialEventsSystemMessageContentModelText struct {
	Text types.String `tfsdk:"text" json:"text,optional"`
}

type BetaDeploymentBudgetModel struct {
	Limit *BetaDeploymentBudgetModelLimit `tfsdk:"limit" json:"limit,required"`
}

type BetaDeploymentBudgetModelLimit struct {
	MaxListCost *BetaDeploymentBudgetLimitMaxListCostModel `tfsdk:"max_list_cost" json:"max_list_cost,optional"`
}

type BetaDeploymentBudgetLimitMaxListCostModel struct {
	Amount   types.String `tfsdk:"amount" json:"amount,required"`
	Currency types.String `tfsdk:"currency" json:"currency,required"`
}

type BetaDeploymentResourcesModel struct {
	GitHubRepository *BetaDeploymentResourcesModelGitHubRepository `tfsdk:"github_repository" json:"github_repository,optional"`
	File             *BetaDeploymentResourcesModelFile             `tfsdk:"file" json:"file,optional"`
	MemoryStore      *BetaDeploymentResourcesModelMemoryStore      `tfsdk:"memory_store" json:"memory_store,optional"`
}

type BetaDeploymentResourcesModelGitHubRepository struct {
	URL                         types.String                                          `tfsdk:"url" json:"url,optional"`
	AuthorizationTokenWo        types.String                                          `tfsdk:"authorization_token_wo" json:"authorization_token,optional,no_refresh,write_only"`
	Checkout                    *BetaDeploymentResourcesGitHubRepositoryCheckoutModel `tfsdk:"checkout" json:"checkout,optional"`
	MountPath                   types.String                                          `tfsdk:"mount_path" json:"mount_path,optional"`
	AuthorizationTokenWoVersion types.Int64                                           `tfsdk:"authorization_token_wo_version"`
}

type BetaDeploymentResourcesGitHubRepositoryCheckoutModel struct {
	Branch *BetaDeploymentResourcesGitHubRepositoryCheckoutModelBranch `tfsdk:"branch" json:"branch,optional"`
	Commit *BetaDeploymentResourcesGitHubRepositoryCheckoutModelCommit `tfsdk:"commit" json:"commit,optional"`
}

type BetaDeploymentResourcesGitHubRepositoryCheckoutModelBranch struct {
	Name types.String `tfsdk:"name" json:"name,optional"`
}

type BetaDeploymentResourcesGitHubRepositoryCheckoutModelCommit struct {
	Sha types.String `tfsdk:"sha" json:"sha,optional"`
}

type BetaDeploymentResourcesModelFile struct {
	FileID    types.String `tfsdk:"file_id" json:"file_id,optional"`
	MountPath types.String `tfsdk:"mount_path" json:"mount_path,optional"`
}

type BetaDeploymentResourcesModelMemoryStore struct {
	MemoryStoreID types.String `tfsdk:"memory_store_id" json:"memory_store_id,optional"`
	Access        types.String `tfsdk:"access" json:"access,optional"`
	Instructions  types.String `tfsdk:"instructions" json:"instructions,optional"`
}

type BetaDeploymentScheduleModel struct {
	Cron *BetaDeploymentScheduleModelCron `tfsdk:"cron" json:"cron,required"`
}

type BetaDeploymentScheduleModelCron struct {
	Expression     types.String                        `tfsdk:"expression" json:"expression,optional"`
	Timezone       types.String                        `tfsdk:"timezone" json:"timezone,optional"`
	LastRunAt      timetypes.RFC3339                   `tfsdk:"last_run_at" json:"last_run_at,computed" format:"date-time"`
	UpcomingRunsAt customfield.List[timetypes.RFC3339] `tfsdk:"upcoming_runs_at" json:"upcoming_runs_at,computed"`
}

type BetaDeploymentAsyncToolsModel struct {
	Enabled  *BetaDeploymentAsyncToolsModelEnabled  `tfsdk:"enabled" json:"enabled,optional"`
	Disabled *BetaDeploymentAsyncToolsModelDisabled `tfsdk:"disabled" json:"disabled,optional"`
}

type BetaDeploymentAsyncToolsModelEnabled struct {
}

type BetaDeploymentAsyncToolsModelDisabled struct {
}

type BetaDeploymentPausedReasonModel struct {
	Manual *BetaDeploymentPausedReasonModelManual `tfsdk:"manual" json:"manual,computed"`
	Error  *BetaDeploymentPausedReasonModelError  `tfsdk:"error" json:"error,computed"`
}

type BetaDeploymentPausedReasonModelManual struct {
}

type BetaDeploymentPausedReasonModelError struct {
	Error customfield.NestedObject[BetaDeploymentPausedReasonErrorErrorModel] `tfsdk:"error" json:"error,computed"`
}

type BetaDeploymentPausedReasonErrorErrorModel struct {
	EnvironmentArchivedError            *BetaDeploymentPausedReasonErrorErrorModelEnvironmentArchivedError            `tfsdk:"environment_archived_error" json:"environment_archived_error,computed"`
	AgentArchivedError                  *BetaDeploymentPausedReasonErrorErrorModelAgentArchivedError                  `tfsdk:"agent_archived_error" json:"agent_archived_error,computed"`
	EnvironmentNotFoundError            *BetaDeploymentPausedReasonErrorErrorModelEnvironmentNotFoundError            `tfsdk:"environment_not_found_error" json:"environment_not_found_error,computed"`
	VaultNotFoundError                  *BetaDeploymentPausedReasonErrorErrorModelVaultNotFoundError                  `tfsdk:"vault_not_found_error" json:"vault_not_found_error,computed"`
	FileNotFoundError                   *BetaDeploymentPausedReasonErrorErrorModelFileNotFoundError                   `tfsdk:"file_not_found_error" json:"file_not_found_error,computed"`
	SessionResourceNotFoundError        *BetaDeploymentPausedReasonErrorErrorModelSessionResourceNotFoundError        `tfsdk:"session_resource_not_found_error" json:"session_resource_not_found_error,computed"`
	WorkspaceArchivedError              *BetaDeploymentPausedReasonErrorErrorModelWorkspaceArchivedError              `tfsdk:"workspace_archived_error" json:"workspace_archived_error,computed"`
	OrganizationDisabledError           *BetaDeploymentPausedReasonErrorErrorModelOrganizationDisabledError           `tfsdk:"organization_disabled_error" json:"organization_disabled_error,computed"`
	MemoryStoreArchivedError            *BetaDeploymentPausedReasonErrorErrorModelMemoryStoreArchivedError            `tfsdk:"memory_store_archived_error" json:"memory_store_archived_error,computed"`
	SkillNotFoundError                  *BetaDeploymentPausedReasonErrorErrorModelSkillNotFoundError                  `tfsdk:"skill_not_found_error" json:"skill_not_found_error,computed"`
	VaultArchivedError                  *BetaDeploymentPausedReasonErrorErrorModelVaultArchivedError                  `tfsdk:"vault_archived_error" json:"vault_archived_error,computed"`
	UnknownError                        *BetaDeploymentPausedReasonErrorErrorModelUnknownError                        `tfsdk:"unknown_error" json:"unknown_error,computed"`
	SelfHostedResourcesUnsupportedError *BetaDeploymentPausedReasonErrorErrorModelSelfHostedResourcesUnsupportedError `tfsdk:"self_hosted_resources_unsupported_error" json:"self_hosted_resources_unsupported_error,computed"`
	MCPEgressBlockedError               *BetaDeploymentPausedReasonErrorErrorModelMCPEgressBlockedError               `tfsdk:"mcp_egress_blocked_error" json:"mcp_egress_blocked_error,computed"`
}

type BetaDeploymentPausedReasonErrorErrorModelEnvironmentArchivedError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelAgentArchivedError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelEnvironmentNotFoundError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelVaultNotFoundError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelFileNotFoundError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelSessionResourceNotFoundError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelWorkspaceArchivedError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelOrganizationDisabledError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelMemoryStoreArchivedError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelSkillNotFoundError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelVaultArchivedError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelUnknownError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelSelfHostedResourcesUnsupportedError struct {
}

type BetaDeploymentPausedReasonErrorErrorModelMCPEgressBlockedError struct {
}

func (u *BetaDeploymentAgentModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "agent":

		if u.Agent == nil {
			u.Agent = new(BetaDeploymentAgentModelAgent)
		}
		return apijson.Unmarshal(raw, u.Agent)
	default:
		u.Agent = nil
	}
	return nil
}

func (u *BetaDeploymentAgentModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Agent != nil:
		return apijson.UnmarshalComputed(raw, u.Agent)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentAgentModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentAgentModel](state)
	switch {
	case u.Agent != nil:
		return apijson.MarshalVariant(u.Agent, prior, "Agent", update, "type", "agent")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentInitialEventsModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "user.message":
		u.UserDefineOutcome = nil
		u.SystemMessage = nil
		if u.UserMessage == nil {
			u.UserMessage = new(BetaDeploymentInitialEventsModelUserMessage)
		}
		return apijson.Unmarshal(raw, u.UserMessage)
	case "user.define_outcome":
		u.UserMessage = nil
		u.SystemMessage = nil
		if u.UserDefineOutcome == nil {
			u.UserDefineOutcome = new(BetaDeploymentInitialEventsModelUserDefineOutcome)
		}
		return apijson.Unmarshal(raw, u.UserDefineOutcome)
	case "system.message":
		u.UserMessage = nil
		u.UserDefineOutcome = nil
		if u.SystemMessage == nil {
			u.SystemMessage = new(BetaDeploymentInitialEventsModelSystemMessage)
		}
		return apijson.Unmarshal(raw, u.SystemMessage)
	default:
		u.UserMessage = nil
		u.UserDefineOutcome = nil
		u.SystemMessage = nil
	}
	return nil
}

func (u *BetaDeploymentInitialEventsModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.UserMessage != nil:
		return apijson.UnmarshalComputed(raw, u.UserMessage)
	case u.UserDefineOutcome != nil:
		return apijson.UnmarshalComputed(raw, u.UserDefineOutcome)
	case u.SystemMessage != nil:
		return apijson.UnmarshalComputed(raw, u.SystemMessage)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentInitialEventsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentInitialEventsModel](state)
	switch {
	case u.UserMessage != nil:
		return apijson.MarshalVariant(u.UserMessage, prior, "UserMessage", update, "type", "user.message")
	case u.UserDefineOutcome != nil:
		return apijson.MarshalVariant(u.UserDefineOutcome, prior, "UserDefineOutcome", update, "type", "user.define_outcome")
	case u.SystemMessage != nil:
		return apijson.MarshalVariant(u.SystemMessage, prior, "SystemMessage", update, "type", "system.message")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentInitialEventsUserMessageContentModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "text":
		u.Image = nil
		u.Document = nil
		if u.Text == nil {
			u.Text = new(BetaDeploymentInitialEventsUserMessageContentModelText)
		}
		return apijson.Unmarshal(raw, u.Text)
	case "image":
		u.Text = nil
		u.Document = nil
		if u.Image == nil {
			u.Image = new(BetaDeploymentInitialEventsUserMessageContentModelImage)
		}
		return apijson.Unmarshal(raw, u.Image)
	case "document":
		u.Text = nil
		u.Image = nil
		if u.Document == nil {
			u.Document = new(BetaDeploymentInitialEventsUserMessageContentModelDocument)
		}
		return apijson.Unmarshal(raw, u.Document)
	default:
		u.Text = nil
		u.Image = nil
		u.Document = nil
	}
	return nil
}

func (u *BetaDeploymentInitialEventsUserMessageContentModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Text != nil:
		return apijson.UnmarshalComputed(raw, u.Text)
	case u.Image != nil:
		return apijson.UnmarshalComputed(raw, u.Image)
	case u.Document != nil:
		return apijson.UnmarshalComputed(raw, u.Document)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentInitialEventsUserMessageContentModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentInitialEventsUserMessageContentModel](state)
	switch {
	case u.Text != nil:
		return apijson.MarshalVariant(u.Text, prior, "Text", update, "type", "text")
	case u.Image != nil:
		return apijson.MarshalVariant(u.Image, prior, "Image", update, "type", "image")
	case u.Document != nil:
		return apijson.MarshalVariant(u.Document, prior, "Document", update, "type", "document")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentInitialEventsUserMessageContentImageSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "base64":
		u.URL = nil
		u.File = nil
		if u.Base64 == nil {
			u.Base64 = new(BetaDeploymentInitialEventsUserMessageContentImageSourceModelBase64)
		}
		return apijson.Unmarshal(raw, u.Base64)
	case "url":
		u.Base64 = nil
		u.File = nil
		if u.URL == nil {
			u.URL = new(BetaDeploymentInitialEventsUserMessageContentImageSourceModelURL)
		}
		return apijson.Unmarshal(raw, u.URL)
	case "file":
		u.Base64 = nil
		u.URL = nil
		if u.File == nil {
			u.File = new(BetaDeploymentInitialEventsUserMessageContentImageSourceModelFile)
		}
		return apijson.Unmarshal(raw, u.File)
	default:
		u.Base64 = nil
		u.URL = nil
		u.File = nil
	}
	return nil
}

func (u *BetaDeploymentInitialEventsUserMessageContentImageSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Base64 != nil:
		return apijson.UnmarshalComputed(raw, u.Base64)
	case u.URL != nil:
		return apijson.UnmarshalComputed(raw, u.URL)
	case u.File != nil:
		return apijson.UnmarshalComputed(raw, u.File)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentInitialEventsUserMessageContentImageSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentInitialEventsUserMessageContentImageSourceModel](state)
	switch {
	case u.Base64 != nil:
		return apijson.MarshalVariant(u.Base64, prior, "Base64", update, "type", "base64")
	case u.URL != nil:
		return apijson.MarshalVariant(u.URL, prior, "URL", update, "type", "url")
	case u.File != nil:
		return apijson.MarshalVariant(u.File, prior, "File", update, "type", "file")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentInitialEventsUserMessageContentDocumentSourceModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "base64":
		u.Text = nil
		u.URL = nil
		u.File = nil
		if u.Base64 == nil {
			u.Base64 = new(BetaDeploymentInitialEventsUserMessageContentDocumentSourceModelBase64)
		}
		return apijson.Unmarshal(raw, u.Base64)
	case "text":
		u.Base64 = nil
		u.URL = nil
		u.File = nil
		if u.Text == nil {
			u.Text = new(BetaDeploymentInitialEventsUserMessageContentDocumentSourceModelText)
		}
		return apijson.Unmarshal(raw, u.Text)
	case "url":
		u.Base64 = nil
		u.Text = nil
		u.File = nil
		if u.URL == nil {
			u.URL = new(BetaDeploymentInitialEventsUserMessageContentDocumentSourceModelURL)
		}
		return apijson.Unmarshal(raw, u.URL)
	case "file":
		u.Base64 = nil
		u.Text = nil
		u.URL = nil
		if u.File == nil {
			u.File = new(BetaDeploymentInitialEventsUserMessageContentDocumentSourceModelFile)
		}
		return apijson.Unmarshal(raw, u.File)
	default:
		u.Base64 = nil
		u.Text = nil
		u.URL = nil
		u.File = nil
	}
	return nil
}

func (u *BetaDeploymentInitialEventsUserMessageContentDocumentSourceModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Base64 != nil:
		return apijson.UnmarshalComputed(raw, u.Base64)
	case u.Text != nil:
		return apijson.UnmarshalComputed(raw, u.Text)
	case u.URL != nil:
		return apijson.UnmarshalComputed(raw, u.URL)
	case u.File != nil:
		return apijson.UnmarshalComputed(raw, u.File)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentInitialEventsUserMessageContentDocumentSourceModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentInitialEventsUserMessageContentDocumentSourceModel](state)
	switch {
	case u.Base64 != nil:
		return apijson.MarshalVariant(u.Base64, prior, "Base64", update, "type", "base64")
	case u.Text != nil:
		return apijson.MarshalVariant(u.Text, prior, "Text", update, "media_type", "text/plain", "type", "text")
	case u.URL != nil:
		return apijson.MarshalVariant(u.URL, prior, "URL", update, "type", "url")
	case u.File != nil:
		return apijson.MarshalVariant(u.File, prior, "File", update, "type", "file")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentInitialEventsUserDefineOutcomeRubricModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "file":
		u.Text = nil
		if u.File == nil {
			u.File = new(BetaDeploymentInitialEventsUserDefineOutcomeRubricModelFile)
		}
		return apijson.Unmarshal(raw, u.File)
	case "text":
		u.File = nil
		if u.Text == nil {
			u.Text = new(BetaDeploymentInitialEventsUserDefineOutcomeRubricModelText)
		}
		return apijson.Unmarshal(raw, u.Text)
	default:
		u.File = nil
		u.Text = nil
	}
	return nil
}

func (u *BetaDeploymentInitialEventsUserDefineOutcomeRubricModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.File != nil:
		return apijson.UnmarshalComputed(raw, u.File)
	case u.Text != nil:
		return apijson.UnmarshalComputed(raw, u.Text)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentInitialEventsUserDefineOutcomeRubricModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentInitialEventsUserDefineOutcomeRubricModel](state)
	switch {
	case u.File != nil:
		return apijson.MarshalVariant(u.File, prior, "File", update, "type", "file")
	case u.Text != nil:
		return apijson.MarshalVariant(u.Text, prior, "Text", update, "type", "text")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentInitialEventsSystemMessageContentModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "text":

		if u.Text == nil {
			u.Text = new(BetaDeploymentInitialEventsSystemMessageContentModelText)
		}
		return apijson.Unmarshal(raw, u.Text)
	default:
		u.Text = nil
	}
	return nil
}

func (u *BetaDeploymentInitialEventsSystemMessageContentModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Text != nil:
		return apijson.UnmarshalComputed(raw, u.Text)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentInitialEventsSystemMessageContentModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentInitialEventsSystemMessageContentModel](state)
	switch {
	case u.Text != nil:
		return apijson.MarshalVariant(u.Text, prior, "Text", update, "type", "text")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentBudgetModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "limit":

		if u.Limit == nil {
			u.Limit = new(BetaDeploymentBudgetModelLimit)
		}
		return apijson.Unmarshal(raw, u.Limit)
	default:
		u.Limit = nil
	}
	return nil
}

func (u *BetaDeploymentBudgetModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Limit != nil:
		return apijson.UnmarshalComputed(raw, u.Limit)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentBudgetModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentBudgetModel](state)
	switch {
	case u.Limit != nil:
		return apijson.MarshalVariant(u.Limit, prior, "Limit", update, "type", "limit")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentResourcesModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "github_repository":
		u.File = nil
		u.MemoryStore = nil
		if u.GitHubRepository == nil {
			u.GitHubRepository = new(BetaDeploymentResourcesModelGitHubRepository)
		}
		return apijson.Unmarshal(raw, u.GitHubRepository)
	case "file":
		u.GitHubRepository = nil
		u.MemoryStore = nil
		if u.File == nil {
			u.File = new(BetaDeploymentResourcesModelFile)
		}
		return apijson.Unmarshal(raw, u.File)
	case "memory_store":
		u.GitHubRepository = nil
		u.File = nil
		if u.MemoryStore == nil {
			u.MemoryStore = new(BetaDeploymentResourcesModelMemoryStore)
		}
		return apijson.Unmarshal(raw, u.MemoryStore)
	default:
		u.GitHubRepository = nil
		u.File = nil
		u.MemoryStore = nil
	}
	return nil
}

func (u *BetaDeploymentResourcesModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.GitHubRepository != nil:
		return apijson.UnmarshalComputed(raw, u.GitHubRepository)
	case u.File != nil:
		return apijson.UnmarshalComputed(raw, u.File)
	case u.MemoryStore != nil:
		return apijson.UnmarshalComputed(raw, u.MemoryStore)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentResourcesModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentResourcesModel](state)
	switch {
	case u.GitHubRepository != nil:
		return apijson.MarshalVariant(u.GitHubRepository, prior, "GitHubRepository", update, "type", "github_repository")
	case u.File != nil:
		return apijson.MarshalVariant(u.File, prior, "File", update, "type", "file")
	case u.MemoryStore != nil:
		return apijson.MarshalVariant(u.MemoryStore, prior, "MemoryStore", update, "type", "memory_store")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentResourcesGitHubRepositoryCheckoutModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "branch":
		u.Commit = nil
		if u.Branch == nil {
			u.Branch = new(BetaDeploymentResourcesGitHubRepositoryCheckoutModelBranch)
		}
		return apijson.Unmarshal(raw, u.Branch)
	case "commit":
		u.Branch = nil
		if u.Commit == nil {
			u.Commit = new(BetaDeploymentResourcesGitHubRepositoryCheckoutModelCommit)
		}
		return apijson.Unmarshal(raw, u.Commit)
	default:
		u.Branch = nil
		u.Commit = nil
	}
	return nil
}

func (u *BetaDeploymentResourcesGitHubRepositoryCheckoutModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Branch != nil:
		return apijson.UnmarshalComputed(raw, u.Branch)
	case u.Commit != nil:
		return apijson.UnmarshalComputed(raw, u.Commit)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentResourcesGitHubRepositoryCheckoutModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentResourcesGitHubRepositoryCheckoutModel](state)
	switch {
	case u.Branch != nil:
		return apijson.MarshalVariant(u.Branch, prior, "Branch", update, "type", "branch")
	case u.Commit != nil:
		return apijson.MarshalVariant(u.Commit, prior, "Commit", update, "type", "commit")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentScheduleModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "cron":

		if u.Cron == nil {
			u.Cron = new(BetaDeploymentScheduleModelCron)
		}
		return apijson.Unmarshal(raw, u.Cron)
	default:
		u.Cron = nil
	}
	return nil
}

func (u *BetaDeploymentScheduleModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Cron != nil:
		return apijson.UnmarshalComputed(raw, u.Cron)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentScheduleModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentScheduleModel](state)
	switch {
	case u.Cron != nil:
		return apijson.MarshalVariant(u.Cron, prior, "Cron", update, "type", "cron")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentAsyncToolsModel) UnmarshalJSON(raw []byte) error {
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
			u.Enabled = new(BetaDeploymentAsyncToolsModelEnabled)
		}
		return apijson.Unmarshal(raw, u.Enabled)
	case "disabled":
		u.Enabled = nil
		if u.Disabled == nil {
			u.Disabled = new(BetaDeploymentAsyncToolsModelDisabled)
		}
		return apijson.Unmarshal(raw, u.Disabled)
	default:
		u.Enabled = nil
		u.Disabled = nil
	}
	return nil
}

func (u *BetaDeploymentAsyncToolsModel) UnmarshalComputedJSON(raw []byte) error {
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

func (u BetaDeploymentAsyncToolsModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentAsyncToolsModel](state)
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

func (u *BetaDeploymentPausedReasonModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "manual":
		u.Error = nil
		if u.Manual == nil {
			u.Manual = new(BetaDeploymentPausedReasonModelManual)
		}
		return apijson.Unmarshal(raw, u.Manual)
	case "error":
		u.Manual = nil
		if u.Error == nil {
			u.Error = new(BetaDeploymentPausedReasonModelError)
		}
		return apijson.Unmarshal(raw, u.Error)
	default:
		u.Manual = nil
		u.Error = nil
	}
	return nil
}

func (u *BetaDeploymentPausedReasonModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.Manual != nil:
		return apijson.UnmarshalComputed(raw, u.Manual)
	case u.Error != nil:
		return apijson.UnmarshalComputed(raw, u.Error)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentPausedReasonModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentPausedReasonModel](state)
	switch {
	case u.Manual != nil:
		return apijson.MarshalVariant(u.Manual, prior, "Manual", update, "type", "manual")
	case u.Error != nil:
		return apijson.MarshalVariant(u.Error, prior, "Error", update, "type", "error")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

func (u *BetaDeploymentPausedReasonErrorErrorModel) UnmarshalJSON(raw []byte) error {
	if u == nil {
		return nil
	}

	// Route the flat wire object into the one variant named by its
	// discriminator. The matched arm is kept (decoded over) so fields
	// the response omits survive; every other arm is cleared.
	switch gjson.GetBytes(raw, "type").String() {
	case "environment_archived_error":
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
		if u.EnvironmentArchivedError == nil {
			u.EnvironmentArchivedError = new(BetaDeploymentPausedReasonErrorErrorModelEnvironmentArchivedError)
		}
		return apijson.Unmarshal(raw, u.EnvironmentArchivedError)
	case "agent_archived_error":
		u.EnvironmentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
		if u.AgentArchivedError == nil {
			u.AgentArchivedError = new(BetaDeploymentPausedReasonErrorErrorModelAgentArchivedError)
		}
		return apijson.Unmarshal(raw, u.AgentArchivedError)
	case "environment_not_found_error":
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
		if u.EnvironmentNotFoundError == nil {
			u.EnvironmentNotFoundError = new(BetaDeploymentPausedReasonErrorErrorModelEnvironmentNotFoundError)
		}
		return apijson.Unmarshal(raw, u.EnvironmentNotFoundError)
	case "vault_not_found_error":
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
		if u.VaultNotFoundError == nil {
			u.VaultNotFoundError = new(BetaDeploymentPausedReasonErrorErrorModelVaultNotFoundError)
		}
		return apijson.Unmarshal(raw, u.VaultNotFoundError)
	case "file_not_found_error":
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
		if u.FileNotFoundError == nil {
			u.FileNotFoundError = new(BetaDeploymentPausedReasonErrorErrorModelFileNotFoundError)
		}
		return apijson.Unmarshal(raw, u.FileNotFoundError)
	case "session_resource_not_found_error":
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
		if u.SessionResourceNotFoundError == nil {
			u.SessionResourceNotFoundError = new(BetaDeploymentPausedReasonErrorErrorModelSessionResourceNotFoundError)
		}
		return apijson.Unmarshal(raw, u.SessionResourceNotFoundError)
	case "workspace_archived_error":
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
		if u.WorkspaceArchivedError == nil {
			u.WorkspaceArchivedError = new(BetaDeploymentPausedReasonErrorErrorModelWorkspaceArchivedError)
		}
		return apijson.Unmarshal(raw, u.WorkspaceArchivedError)
	case "organization_disabled_error":
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
		if u.OrganizationDisabledError == nil {
			u.OrganizationDisabledError = new(BetaDeploymentPausedReasonErrorErrorModelOrganizationDisabledError)
		}
		return apijson.Unmarshal(raw, u.OrganizationDisabledError)
	case "memory_store_archived_error":
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
		if u.MemoryStoreArchivedError == nil {
			u.MemoryStoreArchivedError = new(BetaDeploymentPausedReasonErrorErrorModelMemoryStoreArchivedError)
		}
		return apijson.Unmarshal(raw, u.MemoryStoreArchivedError)
	case "skill_not_found_error":
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
		if u.SkillNotFoundError == nil {
			u.SkillNotFoundError = new(BetaDeploymentPausedReasonErrorErrorModelSkillNotFoundError)
		}
		return apijson.Unmarshal(raw, u.SkillNotFoundError)
	case "vault_archived_error":
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
		if u.VaultArchivedError == nil {
			u.VaultArchivedError = new(BetaDeploymentPausedReasonErrorErrorModelVaultArchivedError)
		}
		return apijson.Unmarshal(raw, u.VaultArchivedError)
	case "unknown_error":
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
		if u.UnknownError == nil {
			u.UnknownError = new(BetaDeploymentPausedReasonErrorErrorModelUnknownError)
		}
		return apijson.Unmarshal(raw, u.UnknownError)
	case "self_hosted_resources_unsupported_error":
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.MCPEgressBlockedError = nil
		if u.SelfHostedResourcesUnsupportedError == nil {
			u.SelfHostedResourcesUnsupportedError = new(BetaDeploymentPausedReasonErrorErrorModelSelfHostedResourcesUnsupportedError)
		}
		return apijson.Unmarshal(raw, u.SelfHostedResourcesUnsupportedError)
	case "mcp_egress_blocked_error":
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		if u.MCPEgressBlockedError == nil {
			u.MCPEgressBlockedError = new(BetaDeploymentPausedReasonErrorErrorModelMCPEgressBlockedError)
		}
		return apijson.Unmarshal(raw, u.MCPEgressBlockedError)
	default:
		u.EnvironmentArchivedError = nil
		u.AgentArchivedError = nil
		u.EnvironmentNotFoundError = nil
		u.VaultNotFoundError = nil
		u.FileNotFoundError = nil
		u.SessionResourceNotFoundError = nil
		u.WorkspaceArchivedError = nil
		u.OrganizationDisabledError = nil
		u.MemoryStoreArchivedError = nil
		u.SkillNotFoundError = nil
		u.VaultArchivedError = nil
		u.UnknownError = nil
		u.SelfHostedResourcesUnsupportedError = nil
		u.MCPEgressBlockedError = nil
	}
	return nil
}

func (u *BetaDeploymentPausedReasonErrorErrorModel) UnmarshalComputedJSON(raw []byte) error {
	if u == nil {
		return nil
	}
	switch {
	case u.EnvironmentArchivedError != nil:
		return apijson.UnmarshalComputed(raw, u.EnvironmentArchivedError)
	case u.AgentArchivedError != nil:
		return apijson.UnmarshalComputed(raw, u.AgentArchivedError)
	case u.EnvironmentNotFoundError != nil:
		return apijson.UnmarshalComputed(raw, u.EnvironmentNotFoundError)
	case u.VaultNotFoundError != nil:
		return apijson.UnmarshalComputed(raw, u.VaultNotFoundError)
	case u.FileNotFoundError != nil:
		return apijson.UnmarshalComputed(raw, u.FileNotFoundError)
	case u.SessionResourceNotFoundError != nil:
		return apijson.UnmarshalComputed(raw, u.SessionResourceNotFoundError)
	case u.WorkspaceArchivedError != nil:
		return apijson.UnmarshalComputed(raw, u.WorkspaceArchivedError)
	case u.OrganizationDisabledError != nil:
		return apijson.UnmarshalComputed(raw, u.OrganizationDisabledError)
	case u.MemoryStoreArchivedError != nil:
		return apijson.UnmarshalComputed(raw, u.MemoryStoreArchivedError)
	case u.SkillNotFoundError != nil:
		return apijson.UnmarshalComputed(raw, u.SkillNotFoundError)
	case u.VaultArchivedError != nil:
		return apijson.UnmarshalComputed(raw, u.VaultArchivedError)
	case u.UnknownError != nil:
		return apijson.UnmarshalComputed(raw, u.UnknownError)
	case u.SelfHostedResourcesUnsupportedError != nil:
		return apijson.UnmarshalComputed(raw, u.SelfHostedResourcesUnsupportedError)
	case u.MCPEgressBlockedError != nil:
		return apijson.UnmarshalComputed(raw, u.MCPEgressBlockedError)
	}
	return u.UnmarshalJSON(raw)
}

func (u BetaDeploymentPausedReasonErrorErrorModel) MarshalJSONWithState(_ any, state any) ([]byte, error) {
	prior, update := apijson.UnionPrior[BetaDeploymentPausedReasonErrorErrorModel](state)
	switch {
	case u.EnvironmentArchivedError != nil:
		return apijson.MarshalVariant(u.EnvironmentArchivedError, prior, "EnvironmentArchivedError", update, "type", "environment_archived_error")
	case u.AgentArchivedError != nil:
		return apijson.MarshalVariant(u.AgentArchivedError, prior, "AgentArchivedError", update, "type", "agent_archived_error")
	case u.EnvironmentNotFoundError != nil:
		return apijson.MarshalVariant(u.EnvironmentNotFoundError, prior, "EnvironmentNotFoundError", update, "type", "environment_not_found_error")
	case u.VaultNotFoundError != nil:
		return apijson.MarshalVariant(u.VaultNotFoundError, prior, "VaultNotFoundError", update, "type", "vault_not_found_error")
	case u.FileNotFoundError != nil:
		return apijson.MarshalVariant(u.FileNotFoundError, prior, "FileNotFoundError", update, "type", "file_not_found_error")
	case u.SessionResourceNotFoundError != nil:
		return apijson.MarshalVariant(u.SessionResourceNotFoundError, prior, "SessionResourceNotFoundError", update, "type", "session_resource_not_found_error")
	case u.WorkspaceArchivedError != nil:
		return apijson.MarshalVariant(u.WorkspaceArchivedError, prior, "WorkspaceArchivedError", update, "type", "workspace_archived_error")
	case u.OrganizationDisabledError != nil:
		return apijson.MarshalVariant(u.OrganizationDisabledError, prior, "OrganizationDisabledError", update, "type", "organization_disabled_error")
	case u.MemoryStoreArchivedError != nil:
		return apijson.MarshalVariant(u.MemoryStoreArchivedError, prior, "MemoryStoreArchivedError", update, "type", "memory_store_archived_error")
	case u.SkillNotFoundError != nil:
		return apijson.MarshalVariant(u.SkillNotFoundError, prior, "SkillNotFoundError", update, "type", "skill_not_found_error")
	case u.VaultArchivedError != nil:
		return apijson.MarshalVariant(u.VaultArchivedError, prior, "VaultArchivedError", update, "type", "vault_archived_error")
	case u.UnknownError != nil:
		return apijson.MarshalVariant(u.UnknownError, prior, "UnknownError", update, "type", "unknown_error")
	case u.SelfHostedResourcesUnsupportedError != nil:
		return apijson.MarshalVariant(u.SelfHostedResourcesUnsupportedError, prior, "SelfHostedResourcesUnsupportedError", update, "type", "self_hosted_resources_unsupported_error")
	case u.MCPEgressBlockedError != nil:
		return apijson.MarshalVariant(u.MCPEgressBlockedError, prior, "MCPEgressBlockedError", update, "type", "mcp_egress_blocked_error")
	}
	// No arm set: emit nothing so the parent omits the field rather
	// than sending an explicit null.
	return nil, nil
}

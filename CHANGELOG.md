# Changelog

## [0.5.1](https://github.com/anthropics/terraform-provider-anthropic/compare/v0.5.0...v0.5.1) (2026-12-22)

### Bug Fixes

* **client:** return every item from list data sources

  List data sources used to stop at 1,000 items with no warning. If a list has more, a `for_each` or `count` over it now plans resources for the rest, so review your next plan and import any that already exist. Very long lists are slow, and fail above 256 MB. Set `max_items` to keep a limit.


### Chores

* bump go sdk to v2.27.0
* **docs:** explain compliance state, telemetry content and scope, and schedules with no budget
* **docs:** say what removing an argument with a default does


### Documentation

* **api:** describe who can set Workspace safeguards_storage to none
* use Claude Opus 5.6 and Sonnet 5.6 in examples

## [0.5.0](https://github.com/anthropics/terraform-provider-anthropic/compare/v0.4.0...v0.5.0) (2026-12-21)

### Features

* **api:** remove the endpoint that deletes Admin API keys


### Bug Fixes

* **provider:** keep the beta a resource needs on Google Cloud when the provider block sets `betas`

  With `betas` set only in the provider block, a read such as `data.anthropic_beta_agents` failed on Google Cloud with a 404.

  On Google Cloud the provider block's `betas` now go out together with each request's own beta, as they do on the Claude API. Until now they took its place. So values that the API refuses together now fail on Google Cloud too. For example, the memory resources and data sources (`anthropic_beta_memory_store`, `anthropic_beta_memory_stores`, `anthropic_beta_memory`, `anthropic_beta_memories`) get a 400 when the block has `managed-agents-2026-04-01`. Take such a value out of the block.


### Chores

* bump go sdk to v2.26.0

## [0.4.0](https://github.com/anthropics/terraform-provider-anthropic/compare/v0.3.0...v0.4.0) (2026-12-18)

### Features

* **api:** add none to Workspace safeguards_storage for zero data retention
* manage workspaces and telemetry destinations on Google Cloud

  `anthropic_workspace`, `anthropic_beta_workspace`, `anthropic_telemetry_destination`, `anthropic_beta_telemetry_destination` and their data sources now work with `platform = "google_cloud"`.

* move skills, RBAC groups and RBAC group members out of beta with a `moved` block

  `anthropic_beta_skill`, `anthropic_beta_rbac_group` and `anthropic_beta_rbac_group_member` can now switch to the type without `beta_` and keep the resource. Change the type in the block and its references, remove `betas` from a skill, and add a `moved` block from the old address to the new one. This needs Terraform 1.8 or later. Apply the move before any other change: until then, a plan that changes or destroys the resource shows values that the configuration marks as sensitive. A resource with such a value plans an update that changes nothing. The beta types stay available.

* **provider:** warn about easy-to-miss changes in a plan

  Plans now warn when a change:

  - Turns off the Compliance API
  - Exports prompts and responses from all workspaces
  - May send prompts and responses to a new host
  - Makes a telemetry destination cover every AWS Region
  - Clears `enabled` on a Claude Tag channel or workspace
  - Leaves a scheduled deployment with no budget

  Runs that passed before still pass.


### Bug Fixes

* fail the plan on a private key in a tunnel certificate

  `anthropic_beta_tunnel_certificate` now fails the plan when `ca_certificate_pem` contains a private key, which the API refuses. Before, the apply sent the key, printed it at `TF_LOG=DEBUG` and could archive the working certificate first. A value that is unknown until apply is checked during the apply: the key still isn't sent, but only `create_before_destroy` keeps the working certificate. While the configuration holds a key, `terraform destroy` stops too: remove the key or add `-refresh=false`.


### Chores

* bump go sdk to v2.25.0
* **internal:** remove unreleased code


### Documentation

* **api:** attaching safeguards storage turns retention on with zero data retention
* lead the quick start with federation and `ant auth login`

## [0.3.0](https://github.com/anthropics/terraform-provider-anthropic/compare/v0.2.0...v0.3.0) (2026-12-16)

### ⚠ BREAKING CHANGES

* **api:** remove deprecated fields from beta telemetry destinations

  The beta telemetry destinations resource no longer sends a beta value by default and has the same fields as the generally available API.

  Read `last_error`, `last_error_at` and `last_success_at` under `delivery_health.traces` instead of directly under `delivery_health`. The API's response to a delete has `telemetry_destination_id` instead of `id`.

### Features

* **api:** add anthropic_telemetry_destination and its data sources

  To switch from `anthropic_beta_telemetry_destination` and keep the destination, change the type in the block and its references, remove `betas`, and add a `moved` block from the old address to the new one, which needs Terraform 1.8 or later. Without that block, Terraform plans to destroy the destination and create another. The beta type stays available.

* **api:** remove deprecated fields from beta telemetry destinations


### Bug Fixes

* **provider:** send the provider's betas when signed in with a saved login or workload identity federation


### Chores

* bump go sdk to v2.23.0
* bump go sdk to v2.24.0
* **docs:** use us-east-1 in the External Storage region examples

## [0.2.0](https://github.com/anthropics/terraform-provider-anthropic/compare/v0.1.0...v0.2.0) (2026-12-15)

### ⚠ BREAKING CHANGES

* write settings that were strings, such as `effort = "high"`, as objects

  `effort = "high"` is now `effort = { high = {} }`, and `permission_policy = "always_ask"` is now `permission_policy = { always_ask = {} }`. The name inside the braces is the old value, in lower case.

  To upgrade from 0.1.0:

  1. **Edit your configuration.** Until you do, `validate` and `plan` say "object required, but have string".
  2. **Edit expressions and outputs that read one of these values.** `model.effort == "high"` becomes `model.effort.high != null`. An output that passes a value on changes type, which configurations that read it through `terraform_remote_state` will see.
  3. **Read the first plan before you apply it.** A comparison with a string that you haven't edited gives no error from `validate` or `plan`. `model.effort == "high"` is now always `false`, and `model.effort != "low"` is always `true`. So `count = model.effort == "high" ? 1 : 0` plans to destroy the resource it is on.

  State needs no action: the provider upgrades state from 0.1.0 by itself.

  The settings that change:

  - `anthropic_beta_agent` and `anthropic_beta_bedrock_agent`: `model.effort`, every `permission_policy`, and `user_input` under `web_fetch.url_sources`. On `anthropic_beta_agent`, also `inline_agents` under `multiagent`.
  - `anthropic_beta_claude_tag_slack_channel` and `anthropic_beta_claude_tag_slack_workspace`: `settings.guest_policy` and `settings.reply_mode`.
  - `anthropic_compliance_settings`: `state`.
  - Read-only, so only expressions that read them change: `paused_reason.error.error` on `anthropic_beta_deployment`, `state.disabled.reason` on `anthropic_beta_telemetry_destination`, and `attachment` on `anthropic_external_key`.
  - Data sources: the same attributes, on the data sources that have them. Also `source` on `anthropic_rbac_role`, `anthropic_rbac_roles`, `anthropic_beta_rbac_role` and `anthropic_beta_rbac_roles`, `limits.source` on `anthropic_workspace_rate_limits`, `workspaces` on `anthropic_beta_telemetry_destination` and `anthropic_beta_telemetry_destinations`, and `auth.mcp_oauth.refresh.token_endpoint_auth` on `anthropic_beta_vault_credential` and `anthropic_beta_vault_credentials`.

  What else to expect:

  - `terraform state show` shows nothing for a resource from 0.1.0 until the first `apply` or `apply -refresh-only` with this version, and `terraform show` fails until then.
  - There is no way back to 0.1.0 after that apply. Keep a copy of the state file if you may need one.
  - Leave `-refresh=false` off the first `apply` after the upgrade. State from 0.1.0 doesn't hold the attributes that are new in this version, and with the flag that apply can end with "Provider produced inconsistent result after apply". The change still goes through, and the next plan is clean.

* mark the `url` of an organization webhook as sensitive

  The `url` of `anthropic_beta_organization_webhook`, and of its two data sources, can carry a credential, so plans now show it as `(sensitive value)`. A root module output that passes it on fails with "Output refers to sensitive values" until you add `sensitive = true` to the output.

* plan the default permission policy of a toolset that sets none

  On `anthropic_beta_agent`, a `permission_policy` that the configuration leaves out of a toolset now means the default. That is `always_allow` for `agent_toolset_20260401` and `always_ask` for `mcp_toolset`, and a tool that the configuration lists in `configs` takes the policy of its toolset's `default_config`. Before, a deleted line stayed in force, and a later edit to `tools` reset the policy without the plan saying so. Nothing changes for the tools of a `configs` that the configuration leaves out.

  After you upgrade, an agent plans one update if a policy differs from the default where the configuration writes none: in a `default_config`, or on a tool that it lists in `configs`. For `agent_toolset_20260401` that update loosens the policy to `always_allow`, so read the plan. To keep a policy, do one of two things before you upgrade: write it in the configuration, or list the `default_config` or `configs` that holds it in `ignore_changes`.

### Features

* add `anthropic_beta_external_storage` and `anthropic_beta_workspace`

  `anthropic_beta_external_storage` is a storage bucket in your own cloud account that Anthropic writes inference data to. `anthropic_beta_workspace` attaches it to a workspace, with `inference_data_privacy`. To set or read `inference_data_privacy`, list `efs-2026-10-01` in `betas`, on the resource or data source or in the provider block. Without it, the API refuses a write with "'inference_data_privacy' is not a valid field.", and a read leaves the block out. If you add it to the resource's `betas` later, that plan shows `inference_data_privacy` as known after apply, and the apply reads it. Each type has a data source for one object and one for a list. Anthropic has to enable External Storage for your organization first. Creating the storage also activates it, so set up the bucket and Anthropic's access to it first. An Admin API key can't set `inference_data_privacy`: use an API key that belongs to a user or a service account, or an OAuth token.

  `anthropic_beta_workspace` manages the same workspaces as `anthropic_workspace`, so manage each workspace with one of the two types. Its page says how to move a workspace over.

* add `async_tools` to `anthropic_beta_deployment`

  With `async_tools = { enabled = {} }`, the agent can keep working and respond to messages while its tool calls run. A new deployment defaults to `{ disabled = {} }`. Removing the attribute keeps the current value, so write `{ disabled = {} }` to turn async tools off.

  The API refuses `enabled` if a model that the agent can use doesn't support async tools. The `anthropic_models` data source shows which models do, as `capabilities.async_tools.supported` on each item.

* add `permission_policy` to the custom tools of an agent

  A custom tool on `anthropic_beta_agent` or `anthropic_beta_bedrock_agent` now takes a `permission_policy`, like the toolsets: `{ always_allow = {} }`, `{ always_ask = {} }` or `{ auto = {} }`.

  - **On `anthropic_beta_agent`, a custom tool with no `permission_policy` gets `{ always_allow = {} }`.** Terraform plans, sends and saves that value, and the plan shows it. If you set a custom tool's policy outside Terraform, write it in the configuration or list it under `ignore_changes`. Otherwise the next plan shows it going back to `always_allow`.
  - **On `anthropic_beta_bedrock_agent`, the service fills in a policy that you leave out.** If you edit or move such a tool, a policy set outside Terraform is lost, and the plan only says "(known after apply)".
  - **If you stay on 0.1.0,** updating an agent resets a custom tool's policy that was set outside Terraform to `always_allow`, even when the update doesn't touch the tool. The plan doesn't show it.

* **api:** add delivery_health.traces to beta telemetry destinations

  `anthropic_beta_telemetry_destination` and its two data sources now have a read-only `delivery_health.traces`, which holds `last_error`, `last_error_at` and `last_success_at`. The three attributes of the same names directly under `delivery_health` are deprecated: read them under `delivery_health.traces` instead. They still hold their values.

* **api:** add IAM user and root user caller types for Amazon Bedrock
* **api:** report automatic approvals of spend-limit increases
* filter the `anthropic_workspaces` data source by `user_profile_ids`

  The data source then returns only the workspaces that have one of these user profiles attached. It takes at most 10 IDs.

* **provider:** refuse a resource that belongs to another organization

  If you change `organization_id` and the credentials to another organization, `plan`, `apply` and `destroy` now stop with "Resource belongs to another organization", and state stays as it was. Before, Terraform dropped organization-level resources such as workspaces from state and created them again in the new organization. To go on, use the first organization's credentials and `organization_id` again, or run `terraform state rm` and then create or import the resource in the new organization.

  The provider can't check this when `organization_id` is `unchecked`, for RBAC groups and their members, or for a resource that an earlier version created and nothing has updated since.

* write settings that were strings, such as `effort = "high"`, as objects


### Bug Fixes

* don't lose the object when a resource is renamed or replaced

  Renaming one of these resources without a `moved` block, or replacing it under `create_before_destroy`, could delete the object while the apply reported success: `anthropic_beta_spend_limit`, `anthropic_workspace_service_account`, `anthropic_federation_rule_workspace`, `anthropic_beta_claude_tag_bundle_target` and `anthropic_beta_claude_tag_slack_channel`. The object now exists when the apply ends. Under `create_before_destroy` it is the same object. After a rename it can be a new object with a new ID, so use a `moved` block to keep the old one.

* don't retry a tunnel or webhook create that may have worked

  Creating an `anthropic_beta_tunnel` or `anthropic_beta_organization_webhook` is now retried only after a 429 or when no connection could be made. After a server error, or when the connection times out or drops before the whole response arrives, the apply fails and warns "The resource may have been created", where 0.1.0 sent the create again without a warning and could leave a second tunnel or webhook. Look for the object, and import or delete it, before you apply again.

* fail the plan on spend limit and bundle target values that go wrong at apply

  `anthropic_beta_spend_limit` now fails the plan on an `amount` that isn't a whole number of at most 19 digits, and on a `period` that isn't in lower case. `anthropic_beta_claude_tag_bundle_target` fails it on a `type` that isn't in lower case. The API refuses all of these values. A change of `period` or `type` replaces the resource, so the apply used to delete the old object and then fail to create the new one. An `amount` with leading zeros still works, and now gets a warning. While the configuration holds a refused value, `terraform destroy` stops too, even for a resource that was never created: correct the value or add `-refresh=false`.

* keep the rest of the credentials file when a saved login is refreshed

  With `profile` or `ANTHROPIC_PROFILE` set to a saved login, a token refresh used to rewrite that login's credentials file with only the fields the provider knew. `account_uuid` and fields that other tools had written were lost. It now keeps them.

* **logging:** keep secrets out of TF_LOG=TRACE output

  At `TF_LOG=TRACE`, `TF_LOG=JSON` and `TF_LOG_PROVIDER=TRACE`, the log showed some attribute values in plain text, including a deployment's `authorization_token_wo`, a vault credential's `mcp_server_url` and `token_endpoint`, and an agent's MCP server URLs. The Terraform plugin framework printed them, and it no longer does.

  The framework's own TRACE lines are gone from the log, and `TF_LOG_SDK_FRAMEWORK=TRACE` does not bring them back. Its DEBUG lines and the provider's request and response logs are unchanged.

* manage a workspace's resources with an API key that isn't scoped to a workspace

  Set `workspace_id` in the provider block, and such a key manages that workspace's agents, skills and vaults as well as the organization-level resources it could already manage. Before, the run stopped with "Workspace check failed". Without `workspace_id`, the API still refuses each workspace-level resource with "This API key is not scoped to a workspace".

  The run stops at the start if the key can't use the workspace. An Admin API key still can't be combined with `workspace_id`. Nothing changes for other credentials.

* mark the `url` of an organization webhook as sensitive
* plan a federation rule's workspace_id again after its last workspace is removed

  When someone removed the last workspace of an `anthropic_federation_rule` outside Terraform, the plan said "No changes", and the next update of anything else on the rule quietly enabled it in `workspace_id` again. Now the plan adds `workspace_id`, as it already did when the rule had other workspaces left, and the apply enables the rule there again. With `ignore_changes = [workspace_id]`, the rule stays without a workspace.

* plan the default permission policy of a toolset that sets none
* **provider:** log the organization a run acts in instead of warning on every run

  The "Anthropic organization" warning no longer prints on every `plan` and `apply`, where it could bury other warnings. Its text, which names the organization, workspace or cloud account that the run acts in, now goes to the provider's debug log: run Terraform with `TF_LOG_PROVIDER=DEBUG` and look for "This run reads and changes". Its advice for an Admin API key, or a key that isn't scoped to a workspace, now also appears on the error of a resource that the key can't manage.

  Credentials for another organization, workspace or AWS account still stop the run. `organization_id = "unchecked"` still warns "Organization check disabled", and `aws_account_id = "unchecked"` now has a warning of its own, "AWS account check disabled".

* **provider:** trim `workspace_id` on Bedrock and warn about inputs the API refuses

  On Amazon Bedrock, whitespace around `workspace_id` is now dropped, as it already is on `aws`, and a value of only blanks means the default project. A plan now warns about a null value in `metadata` or `tags`, and about a memory `precondition` whose hash is missing or malformed. These are warnings only, so every run ends as it did before.

* publish no new version when an imported skill's files are unchanged

  The first apply after an import of `anthropic_skill` or `anthropic_beta_skill` used to publish the configured files as a new version, even when they were the files of the latest version. Agents that follow the latest version picked it up. The first plan still adds the `file` blocks, but now it leaves `latest_version_id` as it is, and the apply publishes nothing.

  To compare the files, the import downloads them. Not every organization or credential can do that: the import then warns "Skill files were not read", and the first apply publishes a version as before. So does the first apply of a skill that 0.1.0 imported.

* read every page in list data sources and `find_one_by`

  `anthropic_workspaces`, `anthropic_models`, `anthropic_organization_users` and `anthropic_beta_organization_webhooks` used to stop at an empty page, even when the API said that more results follow. They now read on, so `items` can be longer. Anything built from the list, such as a `for_each` or a count, can then change, and the plan shows it.

  `find_one_by` on `anthropic_organization_user` counts matches on later pages too. It can now fail with "More than one match for find_one_by", or find a match that it used to miss.

* record workspace_id when a federation rule with one workspace is imported

  An import of `anthropic_federation_rule` used to leave `workspace_id` empty. The first plan then added it and updated the rule, even when the configuration named the workspace the rule was already enabled in. The import now records the workspace of a rule that is enabled in exactly one and doesn't apply to all workspaces, so that plan is empty, and `terraform plan -generate-config-out` fills in `workspace_id`. A rule enabled in several workspaces is imported as before.

  Two things differ after such an import. A configuration that leaves `workspace_id` out plans one update, which takes it out of state and leaves the rule's workspaces as they are. A configuration that names another workspace moves the rule there: before, the rule stayed enabled in both. Nothing changes for a rule that is already in state.

* update an `mcp_oauth` vault credential after its token expires

  Once the `expires_at` of an `mcp_oauth` credential had passed, an update to its `anthropic_beta_vault_credential` failed at apply unless it also set a later `expires_at`. Even a new `display_name`, new `metadata` or a new token failed. The API refuses an `expires_at` in the past, and every update sent it. An update now sends `expires_at` only when it changes.

  A new `access_token_wo` with no new `expires_at` now applies, and the new token keeps the old expiry. So set `expires_at` whenever you change the token.


### Chores

* **api:** deprecate three delivery_health fields on telemetry destinations
* bump go sdk to v2.20.0
* bump go sdk to v2.21.0
* bump go sdk to v2.22.0
* **deps:** bump gRPC, go-plugin and other Go modules
* **docs:** update field descriptions for Amazon Bedrock
* **docs:** update the External Storage and beta workspace pages
* **internal:** run the breaking change check on a larger machine
* **internal:** set up releases
* **internal:** speed up CI
* **internal:** update code owners
* **internal:** use newer TLS settings in CI


### Build System

* **deps:** bump `golang.org/x/oauth2` to 0.38.0 and `go.yaml.in/yaml/v3` to 3.0.6

  Neither bump changes how the provider behaves. Dependencies that only its tests and CI use move too.

* **deps:** bump `terraform-plugin-testing` to 1.16.0

  Only the provider's own tests use this module. It is not part of the released provider, so nothing changes for users.

* require Go 1.26.12 or later

  This Go version prefers P-384 to X25519 in TLS handshakes. If a server, proxy or firewall rejects the connection, set `GODEBUG=tlsdemote256ecc=0`.

## 0.1.0 (2026-12-03)

Initial public beta release.

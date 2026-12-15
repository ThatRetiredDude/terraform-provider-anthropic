feat!: write settings that were strings, such as `effort = "high"`, as objects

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

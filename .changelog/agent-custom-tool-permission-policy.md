feat: add `permission_policy` to the custom tools of an agent

A custom tool on `anthropic_beta_agent` or `anthropic_beta_bedrock_agent` now takes a `permission_policy`, like the toolsets: `{ always_allow = {} }`, `{ always_ask = {} }` or `{ auto = {} }`.

- **On `anthropic_beta_agent`, a custom tool with no `permission_policy` gets `{ always_allow = {} }`.** Terraform plans, sends and saves that value, and the plan shows it. If you set a custom tool's policy outside Terraform, write it in the configuration or list it under `ignore_changes`. Otherwise the next plan shows it going back to `always_allow`.
- **On `anthropic_beta_bedrock_agent`, the service fills in a policy that you leave out.** If you edit or move such a tool, a policy set outside Terraform is lost, and the plan only says "(known after apply)".
- **If you stay on 0.1.0,** updating an agent resets a custom tool's policy that was set outside Terraform to `always_allow`, even when the update doesn't touch the tool. The plan doesn't show it.

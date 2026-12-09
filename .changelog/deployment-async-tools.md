feat: add `async_tools` to `anthropic_beta_deployment`

With `async_tools = { enabled = {} }`, the agent can keep working and respond to messages while its tool calls run. A new deployment defaults to `{ disabled = {} }`. Removing the attribute keeps the current value, so write `{ disabled = {} }` to turn async tools off.

The API refuses `enabled` if a model that the agent can use doesn't support async tools. The `anthropic_models` data source shows which models do, as `capabilities.async_tools.supported` on each item.

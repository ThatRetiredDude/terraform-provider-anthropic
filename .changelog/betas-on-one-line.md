fix(provider): keep the beta a resource needs on Google Cloud when the provider block sets `betas`

With `betas` set only in the provider block, a read such as `data.anthropic_beta_agents` failed on Google Cloud with a 404.

On Google Cloud the provider block's `betas` now go out together with each request's own beta, as they do on the Claude API. Until now they took its place. So values that the API refuses together now fail on Google Cloud too. For example, the memory resources and data sources (`anthropic_beta_memory_store`, `anthropic_beta_memory_stores`, `anthropic_beta_memory`, `anthropic_beta_memories`) get a 400 when the block has `managed-agents-2026-04-01`. Take such a value out of the block.

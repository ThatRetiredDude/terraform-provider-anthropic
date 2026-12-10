fix: record workspace_id when a federation rule with one workspace is imported

An import of `anthropic_federation_rule` used to leave `workspace_id` empty. The first plan then added it and updated the rule, even when the configuration named the workspace the rule was already enabled in. The import now records the workspace of a rule that is enabled in exactly one and doesn't apply to all workspaces, so that plan is empty, and `terraform plan -generate-config-out` fills in `workspace_id`. A rule enabled in several workspaces is imported as before.

Two things differ after such an import. A configuration that leaves `workspace_id` out plans one update, which takes it out of state and leaves the rule's workspaces as they are. A configuration that names another workspace moves the rule there: before, the rule stayed enabled in both. Nothing changes for a rule that is already in state.

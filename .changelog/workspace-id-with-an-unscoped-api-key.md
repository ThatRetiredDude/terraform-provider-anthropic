fix: manage a workspace's resources with an API key that isn't scoped to a workspace

Set `workspace_id` in the provider block, and such a key manages that workspace's agents, skills and vaults as well as the organization-level resources it could already manage. Before, the run stopped with "Workspace check failed". Without `workspace_id`, the API still refuses each workspace-level resource with "This API key is not scoped to a workspace".

The run stops at the start if the key can't use the workspace. An Admin API key still can't be combined with `workspace_id`. Nothing changes for other credentials.

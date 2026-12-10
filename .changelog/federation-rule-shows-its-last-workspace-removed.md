fix: plan a federation rule's workspace_id again after its last workspace is removed

When someone removed the last workspace of an `anthropic_federation_rule` outside Terraform, the plan said "No changes", and the next update of anything else on the rule quietly enabled it in `workspace_id` again. Now the plan adds `workspace_id`, as it already did when the rule had other workspaces left, and the apply enables the rule there again. With `ignore_changes = [workspace_id]`, the rule stays without a workspace.

feat(provider): warn about easy-to-miss changes in a plan

Plans now warn when a change:

- Turns off the Compliance API
- Exports prompts and responses from all workspaces
- May send prompts and responses to a new host
- Makes a telemetry destination cover every AWS Region
- Clears `enabled` on a Claude Tag channel or workspace
- Leaves a scheduled deployment with no budget

Runs that passed before still pass.

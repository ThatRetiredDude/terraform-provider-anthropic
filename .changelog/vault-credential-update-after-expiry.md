fix: update an `mcp_oauth` vault credential after its token expires

Once the `expires_at` of an `mcp_oauth` credential had passed, an update to its `anthropic_beta_vault_credential` failed at apply unless it also set a later `expires_at`. Even a new `display_name`, new `metadata` or a new token failed. The API refuses an `expires_at` in the past, and every update sent it. An update now sends `expires_at` only when it changes.

A new `access_token_wo` with no new `expires_at` now applies, and the new token keeps the old expiry. So set `expires_at` whenever you change the token.

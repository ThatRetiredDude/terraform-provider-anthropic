fix: keep the rest of the credentials file when a saved login is refreshed

With `profile` or `ANTHROPIC_PROFILE` set to a saved login, a token refresh used to rewrite that login's credentials file with only the fields the provider knew. `account_uuid` and fields that other tools had written were lost. It now keeps them.

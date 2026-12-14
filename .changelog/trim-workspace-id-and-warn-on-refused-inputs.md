fix(provider): trim `workspace_id` on Bedrock and warn about inputs the API refuses

On Amazon Bedrock, whitespace around `workspace_id` is now dropped, as it already is on `aws`, and a value of only blanks means the default project. A plan now warns about a null value in `metadata` or `tags`, and about a memory `precondition` whose hash is missing or malformed. These are warnings only, so every run ends as it did before.

fix!: mark the `url` of an organization webhook as sensitive

The `url` of `anthropic_beta_organization_webhook`, and of its two data sources, can carry a credential, so plans now show it as `(sensitive value)`. A root module output that passes it on fails with "Output refers to sensitive values" until you add `sensitive = true` to the output.

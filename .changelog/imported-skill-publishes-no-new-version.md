fix: publish no new version when an imported skill's files are unchanged

The first apply after an import of `anthropic_skill` or `anthropic_beta_skill` used to publish the configured files as a new version, even when they were the files of the latest version. Agents that follow the latest version picked it up. The first plan still adds the `file` blocks, but now it leaves `latest_version_id` as it is, and the apply publishes nothing.

To compare the files, the import downloads them. Not every organization or credential can do that: the import then warns "Skill files were not read", and the first apply publishes a version as before. So does the first apply of a skill that 0.1.0 imported.

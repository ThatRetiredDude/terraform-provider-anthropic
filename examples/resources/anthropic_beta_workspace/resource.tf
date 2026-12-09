resource "anthropic_beta_workspace" "example_beta_workspace" {
  name          = "Workspace Name"
  display_color = "#6C5BB9"
  betas         = ["efs-2026-10-01"]
  tags = {
    env  = "prod"
    team = "platform"
  }
  inference_data_privacy = {
    safeguards_storage = {
      external = {
        external_storage_id = anthropic_beta_external_storage.example_beta_external_storage.id
      }
    }
  }
}

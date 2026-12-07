resource "anthropic_beta_external_storage" "example_beta_external_storage" {
  provider_config = {
    aws = {
      account_id  = "111122223333"
      bucket_name = "acme-safety-retention"
      region      = "us-east-2"
    }
  }
  user_profile_id = "uprof_01SDCCSbTxrXDpWc1phhtcfK"
}

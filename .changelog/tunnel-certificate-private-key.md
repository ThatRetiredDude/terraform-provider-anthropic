fix: fail the plan on a private key in a tunnel certificate

`anthropic_beta_tunnel_certificate` now fails the plan when `ca_certificate_pem` contains a private key, which the API refuses. Before, the apply sent the key, printed it at `TF_LOG=DEBUG` and could archive the working certificate first. A value that is unknown until apply is checked during the apply: the key still isn't sent, but only `create_before_destroy` keeps the working certificate. While the configuration holds a key, `terraform destroy` stops too: remove the key or add `-refresh=false`.

resource "anthropic_telemetry_destination" "example_telemetry_destination" {
  endpoint_url = "https://gateway.example.com"
  workspaces   = { all = {} }
}

resource "rudderstack_source_webhook" "example" {
  name = "example-webhook"

  # Optional. Without this block the source is created with the default config.
  config {
    put_request_details_in_context = false
    user_id_path                   = "data.user.id"
  }
}

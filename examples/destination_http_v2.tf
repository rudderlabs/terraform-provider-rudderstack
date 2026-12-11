resource "rudderstack_destination_http_v2" "example" {
  name = "my-http-v2-webhook"

  config {
    api_url                 = "https://example.com/webhooks/events"
    authentication_enabled  = false
    method                  = "POST"
    format                  = "JSON"
    max_batch_size          = "100"
    supported_message_types = ["track", "identify"]
    request_body_template   = "$$.events"

    event_overrides {
      name                  = "orders"
      events                = ["Order Placed"]
      request_body_template = "{'orders': $$.events}"
    }
  }
}

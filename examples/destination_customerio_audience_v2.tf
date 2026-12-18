resource "rudderstack_destination_customerio_audience_v2" "example" {
  name = "my-customerio-audience"

  config {
    rudder_account_id = "your-account-id"

    connection_mode {
      warehouse = "cloud"
    }
  }
}

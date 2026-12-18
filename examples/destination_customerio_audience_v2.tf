# The account must already exist and have the DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY definition.
resource "rudderstack_destination_customerio_audience_v2" "example" {
  name = "my-customerio-audience"

  config {
    rudder_account_id = "your-account-id"

    connection_mode {
      warehouse = "cloud"
    }
  }
}

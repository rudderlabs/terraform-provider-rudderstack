resource "rudderstack_destination_zendesk_v2" "example" {
  name = "my-zendesk"

  config {
    # Connect a Zendesk OAuth account in the RudderStack UI first.
    rudder_account_id = "your-zendesk-account-id"
    source_name       = "Rudder"

    create_users_as_verified         = false
    send_group_calls_without_user_id = false
    remove_users_from_organization   = false
    search_by_external_id            = false

    connection_mode {
      web = "cloud"
    }
  }
}

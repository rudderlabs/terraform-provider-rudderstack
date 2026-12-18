---
page_title: "rudderstack_destination_adobe_analytics Resource - terraform-provider-rudderstack"
subcategory: ""
description: |-
  
---

# rudderstack_destination_adobe_analytics (Resource)

This resource represents the Adobe Analytics destination. For more information check 
https://www.rudderstack.com/docs/destinations/streaming-destinations/adobe-analytics/

## Example Usage

```terraform
resource "rudderstack_destination_adobe_analytics" "example" {
  name = "my-adobe-analytics"

  config {
    tracking_server_url = "http://sampleurl.com"
    report_suite_ids    = "id003, id004"
    # tracking_server_secure_url = "https://securesampleurl.com"
    # ssl_heartbeat = true
    # heartbeat_tracking_server_url= "http://heartbeaturl.com"
    # proxy_normal_url = "http://normalproxy.com"
    # proxy_normal_url_integrity = "sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
    # proxy_heartbeat_url = "http://heartbeatproxy.com"
    # proxy_heartbeat_url_integrity = "sha384-BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"
    # marketing_cloud_org_id = "test_234"
    # drop_visitor_id = false
    # timestamp_optional_reporting = true
    # no_fallback_visitor_id = false
    # prefer_visitor_id = false
    # track_page_name = false
    # context_data_prefix = "ruddertest"
    # product_identifier = "sku"
    # events_to_types = [{
    #   from = "video start"
    #   to   = "heartbeatPlaybackStarted"
    # }]
    # list_delimiter = [{
    #   from = "listPhone"
    #   to   = ","
    # }]
    # props_delimiter = [{
    #   from = "customPhone"
    #   to   = ","
    # }]
    # event_merch_properties = [
    #   "currency"
    # ]
    # product_merch_properties = [
    #   "currency"
    # ]
    # event_filtering {
    #   blacklist = ["one", "two", "three"]
    # }
    # rudder_events_to_adobe_events = [{
    #   from = "product searched"
    #   to   = "ps1,ps2"
    # }]
    # context_data_mapping = [{
    #   from = "page.name"
    #   to   = "pName"
    # }]
    # mobile_event_mapping = [{
    #   from = "page.name"
    #   to   = "pName"
    # }]
    # e_var_mapping = [{
    #   from = "phone"
    #   to   = "1"
    # }]
    # hier_mapping = [{
    #   from = "phone"
    #   to   = "1"
    # }]
    # list_mapping = [{
    #   from = "listPhone"
    #   to   = "1"
    # }]
    # custom_props_mapping = [{
    #   from = "phone"
    #   to   = "1"
    # }]
    # event_merch_event_to_adobe_event = [{
    #   from = "Order Completed"
    #   to   = "merchEvent1"
    # }]
    # product_merch_event_to_adobe_event = [{
    #   from = "Product Ordered"
    #   to   = "MerchProduct1"
    # }]
    # product_merch_evars_map = [{
    #   from = "phone"
    #   to   = "1"
    # }]
    # use_native_sdk {
    #   web          = true
    #   ios          = true
    #   android      = false
    #   react_native = true
    #  }
    # consent_management {
    # 	web = [
    # 		{
    # 			provider = "oneTrust"
    # 			consents = ["one_web", "two_web", "three_web"]
    # 			resolution_strategy = ""
    # 		},
    # 		{
    # 			provider = "ketch"
    # 			consents = ["one_web", "two_web", "three_web"]
    # 			resolution_strategy = ""
    # 		},
    # 		{
    # 			provider = "custom"
    # 			resolution_strategy = "and"
    # 			consents = ["one_web", "two_web", "three_web"]
    # 		}
    # 	]
    # 	android_kotlin = [{
    # 		provider = "ketch"
    # 		consents = ["one_android_kotlin", "two_android_kotlin", "three_android_kotlin"]
    # 		resolution_strategy = ""
    # 	}]
    # 	android = [{
    # 		provider = "ketch"
    # 		consents = ["one_android", "two_android", "three_android"]
    # 		resolution_strategy = ""
    # 	}]
    # 	ios_swift = [{
    # 		provider = "custom"
    # 		resolution_strategy = "and"
    # 		consents = ["one_ios_swift", "two_ios_swift", "three_ios_swift"]
    # 	}]
    # 	ios = [{
    # 		provider = "custom"
    # 		resolution_strategy = "and"
    # 		consents = ["one_ios", "two_ios", "three_ios"]
    # 	}]
    # 	unity = [{
    # 		provider = "custom"
    # 		resolution_strategy = "or"
    # 		consents = ["one_unity", "two_unity", "three_unity"]
    # 	}]
    # 	reactnative = [{
    # 		provider = "custom"
    # 		resolution_strategy = "and"
    # 		consents = ["one_reactnative", "two_reactnative", "three_reactnative"]
    # 	}]
    # 	flutter = [{
    # 		provider = "custom"
    # 		resolution_strategy = "and"
    # 		consents = ["one_flutter", "two_flutter", "three_flutter"]
    # 	}]
    # 	cordova = [{
    # 		provider = "custom"
    # 		resolution_strategy = "and"
    # 		consents = ["one_cordova", "two_cordova", "three_cordova"]
    # 	}]
    # 	amp = [{
    # 		provider = "custom"
    # 		resolution_strategy = "and"
    # 		consents = ["one_amp", "two_amp", "three_amp"]
    # 	}]
    # 	cloud = [{
    # 		provider = "custom"
    # 		resolution_strategy = "and"
    # 		consents = ["one_cloud", "two_cloud", "three_cloud"]
    # 	}]
    # 	warehouse = [{
    # 		provider = "custom"
    # 		resolution_strategy = "and"
    # 		consents = ["one_warehouse", "two_warehouse", "three_warehouse"]
    # 	}]
    # 	shopify = [{
    # 		provider = "custom"
    # 		resolution_strategy = "and"
    # 		consents = ["one_shopify", "two_shopify", "three_shopify"]
    # 	}]
    # }
  }
}
```

> **:warning: Breaking Change**
> 
> Note that from the provider versions 5.0.0 and above, the `use_utf8_charset`, `use_secure_server_side`, `use_legacy_link_name`, `page_name_fallback_tostring` and `send_false_values` properties have been removed. They were never part of the destination definition, so the control plane did not store or read them and setting them had no effect. Remove them from your configuration.

> **:warning: Breaking Change**
> 
> Note that from the provider versions 3.0.0 and above, `onetrust_cookie_categories` property is replaced with `consent_management` that supports multiple consent management providers. Please refer to the example above.

> **:warning: Breaking Change**
> 
> Note that from the provider versions 2.0.0 and above, the schema of `onetrust_cookie_categories` property has been changed. Please refer to the example above.

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `config` (Block List, Min: 1, Max: 1) Destination specific configuration. Check the nested block documenation for more information. (see [below for nested schema](#nestedblock--config))
- `name` (String) Human readable name of the destination. The value has to be unique across all the destinations.

### Optional

- `enabled` (Boolean) An enabled destination allows data to be sent to it.

### Read-Only

- `created_at` (String) Time when the resource was created, in ISO 8601 format.
- `id` (String) The ID of this resource.
- `updated_at` (String) Time when the resource was last updated, in ISO 8601 format.

<a id="nestedblock--config"></a>
### Nested Schema for `config`

Required:

- `report_suite_ids` (String) Enter your Report Suite ID(s). You can add multiple report suite ID's separated by commas.

Optional:

- `consent_management` (Block List, Max: 1) Allows you to specify consent configuration data for multiple providers for each source type. (see [below for nested schema](#nestedblock--config--consent_management))
- `context_data_mapping` (List of Object) You can map Rudder Context data to Adobe Context Data (see [below for nested schema](#nestedatt--config--context_data_mapping))
- `context_data_prefix` (String) Enter your prefix to add before all contextData property.
- `custom_props_mapping` (List of Object) You can map Rudder properties to Adobe Custom properties (see [below for nested schema](#nestedatt--config--custom_props_mapping))
- `drop_visitor_id` (Boolean) Check to Drop Visitor Id.
- `e_var_mapping` (List of Object) You can map Rudder properties to Adobe eVars (see [below for nested schema](#nestedatt--config--e_var_mapping))
- `event_filtering` (Block List, Max: 1) This option allows you to filter the events you want to send to Adobe Analytics. (see [below for nested schema](#nestedblock--config--event_filtering))
- `event_merch_event_to_adobe_event` (List of Object) You can map Rudder events to Adobe merchandise events. (see [below for nested schema](#nestedatt--config--event_merch_event_to_adobe_event))
- `event_merch_properties` (List of String) Currency/Incremental properties to add to merchandise events at event level
- `events_to_types` (List of Object) You can map your Rudder video events with types of Video Events (see [below for nested schema](#nestedatt--config--events_to_types))
- `heartbeat_tracking_server_url` (String) Enter your Heartbeat Tracking Server URL
- `hier_mapping` (List of Object) You can map Rudder properties to Adobe hierarchy properties (see [below for nested schema](#nestedatt--config--hier_mapping))
- `list_delimiter` (List of Object) You can map your Rudder Property with delimiters for list properties (see [below for nested schema](#nestedatt--config--list_delimiter))
- `list_mapping` (List of Object) You can map Rudder properties to Adobe list properties (see [below for nested schema](#nestedatt--config--list_mapping))
- `marketing_cloud_org_id` (String) Enter your Marketing Cloud Organization Id.
- `mobile_event_mapping` (List of Object) You can map Rudder mobile events. (see [below for nested schema](#nestedatt--config--mobile_event_mapping))
- `no_fallback_visitor_id` (Boolean) Check to enable no fallbacks for Visitor ID
- `prefer_visitor_id` (Boolean) Check to prefer Visitor Id
- `product_identifier` (String) Enter your Product Identifier
- `product_merch_evars_map` (List of Object) You can map Rudder properties to eVars at product level (see [below for nested schema](#nestedatt--config--product_merch_evars_map))
- `product_merch_event_to_adobe_event` (List of Object) You can map Rudder events to Adobe merchandise events (see [below for nested schema](#nestedatt--config--product_merch_event_to_adobe_event))
- `product_merch_properties` (List of String) Currency/Incremental properties to add to merchandise events at product level
- `props_delimiter` (List of Object) You can map your Rudder property with delimiters for Adobe custom properties (see [below for nested schema](#nestedatt--config--props_delimiter))
- `proxy_heartbeat_url` (String) Enter your Adobe Analytics Hearbeat SDK URL
- `proxy_heartbeat_url_integrity` (String) SHA-384 integrity hash(es) for the Adobe Analytics Heartbeat SDK URL, separated by single spaces (up to five). Leaving this field unset removes a hash previously set in the dashboard.
- `proxy_normal_url` (String) Enter your Adobe Analytics Javascript SDK URL
- `proxy_normal_url_integrity` (String) SHA-384 integrity hash(es) for the Adobe Analytics JavaScript SDK URL, separated by single spaces (up to five). Leaving this field unset removes a hash previously set in the dashboard.
- `rudder_events_to_adobe_events` (List of Object) You can map Rudder Events to Adobe Custom Events. (see [below for nested schema](#nestedatt--config--rudder_events_to_adobe_events))
- `ssl_heartbeat` (Boolean) Check for Heartbeat calls to be made over https
- `timestamp_option` (String) Enter your Timestamp Option.
- `timestamp_optional_reporting` (Boolean) Check to send both Timestamp and VisitorID for Timestamp Optional Reporting Suites
- `track_page_name` (Boolean) Check to enable pageName for Track Events
- `tracking_server_secure_url` (String) Enter your Tracking Server Secure URL
- `tracking_server_url` (String) Enter your Tracking Server URL
- `use_native_sdk` (Block List, Max: 1) Enable this setting to send events to Adobe Analytics via the device mode. (see [below for nested schema](#nestedblock--config--use_native_sdk))

<a id="nestedblock--config--consent_management"></a>
### Nested Schema for `config.consent_management`

Optional:

- `amp` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--amp))
- `android` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--android))
- `android_kotlin` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--android_kotlin))
- `cloud` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--cloud))
- `cordova` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--cordova))
- `flutter` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--flutter))
- `ios` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--ios))
- `ios_swift` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--ios_swift))
- `reactnative` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--reactnative))
- `shopify` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--shopify))
- `unity` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--unity))
- `warehouse` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--warehouse))
- `web` (List of Object) Allows you to specify consent configuration data for multiple providers. (see [below for nested schema](#nestedatt--config--consent_management--web))

<a id="nestedatt--config--consent_management--amp"></a>
### Nested Schema for `config.consent_management.amp`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)


<a id="nestedatt--config--consent_management--android"></a>
### Nested Schema for `config.consent_management.android`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)


<a id="nestedatt--config--consent_management--android_kotlin"></a>
### Nested Schema for `config.consent_management.android_kotlin`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)


<a id="nestedatt--config--consent_management--cloud"></a>
### Nested Schema for `config.consent_management.cloud`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)


<a id="nestedatt--config--consent_management--cordova"></a>
### Nested Schema for `config.consent_management.cordova`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)


<a id="nestedatt--config--consent_management--flutter"></a>
### Nested Schema for `config.consent_management.flutter`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)


<a id="nestedatt--config--consent_management--ios"></a>
### Nested Schema for `config.consent_management.ios`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)


<a id="nestedatt--config--consent_management--ios_swift"></a>
### Nested Schema for `config.consent_management.ios_swift`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)


<a id="nestedatt--config--consent_management--reactnative"></a>
### Nested Schema for `config.consent_management.reactnative`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)


<a id="nestedatt--config--consent_management--shopify"></a>
### Nested Schema for `config.consent_management.shopify`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)


<a id="nestedatt--config--consent_management--unity"></a>
### Nested Schema for `config.consent_management.unity`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)


<a id="nestedatt--config--consent_management--warehouse"></a>
### Nested Schema for `config.consent_management.warehouse`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)


<a id="nestedatt--config--consent_management--web"></a>
### Nested Schema for `config.consent_management.web`

Optional:

- `consents` (List of String)
- `provider` (String)
- `resolution_strategy` (String)



<a id="nestedatt--config--context_data_mapping"></a>
### Nested Schema for `config.context_data_mapping`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedatt--config--custom_props_mapping"></a>
### Nested Schema for `config.custom_props_mapping`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedatt--config--e_var_mapping"></a>
### Nested Schema for `config.e_var_mapping`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedblock--config--event_filtering"></a>
### Nested Schema for `config.event_filtering`

Optional:

- `blacklist` (List of String) Enter the event names to be blacklisted.
- `whitelist` (List of String) Enter the event names to be whitelisted.


<a id="nestedatt--config--event_merch_event_to_adobe_event"></a>
### Nested Schema for `config.event_merch_event_to_adobe_event`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedatt--config--events_to_types"></a>
### Nested Schema for `config.events_to_types`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedatt--config--hier_mapping"></a>
### Nested Schema for `config.hier_mapping`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedatt--config--list_delimiter"></a>
### Nested Schema for `config.list_delimiter`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedatt--config--list_mapping"></a>
### Nested Schema for `config.list_mapping`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedatt--config--mobile_event_mapping"></a>
### Nested Schema for `config.mobile_event_mapping`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedatt--config--product_merch_evars_map"></a>
### Nested Schema for `config.product_merch_evars_map`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedatt--config--product_merch_event_to_adobe_event"></a>
### Nested Schema for `config.product_merch_event_to_adobe_event`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedatt--config--props_delimiter"></a>
### Nested Schema for `config.props_delimiter`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedatt--config--rudder_events_to_adobe_events"></a>
### Nested Schema for `config.rudder_events_to_adobe_events`

Optional:

- `from` (String)
- `to` (String)


<a id="nestedblock--config--use_native_sdk"></a>
### Nested Schema for `config.use_native_sdk`

Optional:

- `android` (Boolean)
- `ios` (Boolean)
- `react_native` (Boolean)
- `web` (Boolean)

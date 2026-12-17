package destinations_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/rudderlabs/rudder-iac/api/client"

	acc "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/acc"
	cmt "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/cm"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack"
	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

var googleAnalytics4TestConfigs = []c.TestConfig{
	{
		TerraformCreate: `
				api_secret      = "..."
				client_type = "gtag"
				measurement_id  = "G-000000"
			`,
		APICreate: `{
				"apiSecret": "...",
				"typesOfClient": "gtag",
				"measurementId": "G-000000",
				"debugMode": false,
				"sdkBaseUrlIntegrity": "",
				"extendPageViewParams": {"web": false}
			}`,
		TerraformUpdate: `
				api_secret = "..."

				client_type = "gtag"
				measurement_id  = "G-000000"
				firebase_app_id = "..."

				debug_mode              = true
				extend_page_view_params = true
				sdk_base_url            = "https://www.example.com"
				sdk_base_url_integrity  = "sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
				server_container_url    = "https://analytics.example.com"

				pii_properties_to_ignore = [
					{ pii_property = "email" },
					{ pii_property = "phone" }
				]

				use_native_sdk {
					web     = true
					android = true
					ios     = true
				}

				capture_page_view {
					web = "gtag"
				}

				debug_view {
					web = true
				}

				override_client_and_session_ids {
					web = true
				}

				event_filtering {
					blacklist = ["one", "two", "three"]
				}

				consent_management {
					web = [
						{
							provider = "oneTrust"
							consents = ["one_web", "two_web", "three_web"]
							resolution_strategy = ""
						},
						{
							provider = "ketch"
							consents = ["one_web", "two_web", "three_web"]
							resolution_strategy = ""
						},
						{
							provider = "custom"
							resolution_strategy = "and"
							consents = ["one_web", "two_web", "three_web"]
						}
					]
					android = [{
						provider = "ketch"
						consents = ["one_android", "two_android", "three_android"]
						resolution_strategy = ""
					}]
					ios = [{
						provider = "custom"
						resolution_strategy = "and"
						consents = ["one_ios", "two_ios", "three_ios"]
					}]
					unity = [{
						provider = "custom"
						resolution_strategy = "or"
						consents = ["one_unity", "two_unity", "three_unity"]
					}]
					reactnative = [{
						provider = "custom"
						resolution_strategy = "and"
						consents = ["one_reactnative", "two_reactnative", "three_reactnative"]
					}]
					flutter = [{
						provider = "custom"
						resolution_strategy = "and"
						consents = ["one_flutter", "two_flutter", "three_flutter"]
					}]
					cordova = [{
						provider = "custom"
						resolution_strategy = "and"
						consents = ["one_cordova", "two_cordova", "three_cordova"]
					}]
					amp = [{
						provider = "custom"
						resolution_strategy = "and"
						consents = ["one_amp", "two_amp", "three_amp"]
					}]
					cloud = [{
						provider = "custom"
						resolution_strategy = "and"
						consents = ["one_cloud", "two_cloud", "three_cloud"]
					}]
					warehouse = [{
						provider = "custom"
						resolution_strategy = "and"
						consents = ["one_warehouse", "two_warehouse", "three_warehouse"]
					}]
					shopify = [{
						provider = "custom"
						resolution_strategy = "and"
						consents = ["one_shopify", "two_shopify", "three_shopify"]
					}]
				}
			`,
		APIUpdate: `{
				"apiSecret": "...",
				"typesOfClient": "gtag",
				"measurementId": "G-000000",
				"firebaseAppId": "...",
				"debugMode": true,
				"extendPageViewParams": {"web": true},
				"sdkBaseUrl": "https://www.example.com",
				"sdkBaseUrlIntegrity": "sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
				"serverContainerUrl": "https://analytics.example.com",
				"piiPropertiesToIgnore": [
					{"piiProperty": "email"},
					{"piiProperty": "phone"}
				],
				"blacklistedEvents": [
				  {
					"eventName": "one"
				  },
				  {
					"eventName": "two"
				  },
				  {
					"eventName": "three"
				  }
				],
				"eventFilteringOption": "blacklistedEvents",
				"useNativeSDK": {
				  "web": true,
				  "android": true,
				  "ios": true
				},
				"capturePageView": {
				  "web": "gtag"
				},
				"debugView": {
				  "web": true
				},
				"overrideClientAndSessionId": {
				  "web": true
				},
				"consentManagement": {
					"web": [
						{
							"provider": "oneTrust",
							"resolutionStrategy": "",
							"consents": [
								{
									"consent": "one_web"
								},
								{
									"consent": "two_web"
								},
								{
									"consent": "three_web"
								}
							]
						},
						{
							"provider": "ketch",
							"resolutionStrategy": "",
							"consents": [
								{
									"consent": "one_web"
								},
								{
									"consent": "two_web"
								},
								{
									"consent": "three_web"
								}
							]
						},
						{
							"provider": "custom",
							"resolutionStrategy": "and",
							"consents": [
								{
									"consent": "one_web"
								},
								{
									"consent": "two_web"
								},
								{
									"consent": "three_web"
								}
							]
						}
					],
					"android": [
						{
							"provider": "ketch",
							"resolutionStrategy": "",
							"consents": [
								{
									"consent": "one_android"
								},
								{
									"consent": "two_android"
								},
								{
									"consent": "three_android"
								}
							]
						}
					],
					"ios": [
						{
							"provider": "custom",
							"resolutionStrategy": "and",
							"consents": [
								{
									"consent": "one_ios"
								},
								{
									"consent": "two_ios"
								},
								{
									"consent": "three_ios"
								}
							]
						}
					],
					"unity": [
						{
							"provider": "custom",
							"resolutionStrategy": "or",
							"consents": [
								{
									"consent": "one_unity"
								},
								{
									"consent": "two_unity"
								},
								{
									"consent": "three_unity"
								}
							]
						}
					],
					"reactnative": [
						{
							"provider": "custom",
							"resolutionStrategy": "and",
							"consents": [
								{
									"consent": "one_reactnative"
								},
								{
									"consent": "two_reactnative"
								},
								{
									"consent": "three_reactnative"
								}
							]
						}
					],
					"flutter": [
						{
							"provider": "custom",
							"resolutionStrategy": "and",
							"consents": [
								{
									"consent": "one_flutter"
								},
								{
									"consent": "two_flutter"
								},
								{
									"consent": "three_flutter"
								}
							]
						}
					],
					"cordova": [
						{
							"provider": "custom",
							"resolutionStrategy": "and",
							"consents": [
								{
									"consent": "one_cordova"
								},
								{
									"consent": "two_cordova"
								},
								{
									"consent": "three_cordova"
								}
							]
						}
					],
					"amp": [
						{
							"provider": "custom",
							"resolutionStrategy": "and",
							"consents": [
								{
									"consent": "one_amp"
								},
								{
									"consent": "two_amp"
								},
								{
									"consent": "three_amp"
								}
							]
						}
					],
					"cloud": [
						{
							"provider": "custom",
							"resolutionStrategy": "and",
							"consents": [
								{
									"consent": "one_cloud"
								},
								{
									"consent": "two_cloud"
								},
								{
									"consent": "three_cloud"
								}
							]
						}
					],
					"warehouse": [
						{
							"provider": "custom",
							"resolutionStrategy": "and",
							"consents": [
								{
									"consent": "one_warehouse"
								},
								{
									"consent": "two_warehouse"
								},
								{
									"consent": "three_warehouse"
								}
							]
						}
					],
					"shopify": [
						{
							"provider": "custom",
							"resolutionStrategy": "and",
							"consents": [
								{
									"consent": "one_shopify"
								},
								{
									"consent": "two_shopify"
								},
								{
									"consent": "three_shopify"
								}
							]
						}
					]
				}
			}`,
	},
}

func TestDestinationResourceGoogleAnalytics4(t *testing.T) {
	cmt.AssertDestination(t, "google_analytics4", googleAnalytics4TestConfigs)
}

func TestAccDestinationGoogleAnalytics4(t *testing.T) {
	acc.AccAssertDestination(t, "google_analytics4", googleAnalytics4TestConfigs)
}

func TestAccDestinationGoogleAnalytics4ScriptIntegrityRemoval(t *testing.T) {
	const hash = "sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	base := "api_secret = \"...\"\nclient_type = \"gtag\"\nmeasurement_id = \"G-000000\""
	acc.AccAssertDestinationIntegrityRemoval(t, "google_analytics4", base+"\n"+"sdk_base_url_integrity = \""+hash+"\"", base, `{"sdkBaseUrlIntegrity":""}`)
}

// ga4StoredConfig returns the stored config on every read, like the API after a dashboard save.
type ga4StoredConfig struct{ config map[string]any }

func (f *ga4StoredConfig) destination() *client.Destination {
	b, _ := json.Marshal(f.config)
	return &client.Destination{ID: "some-id", Type: "GA4", Version: 1, Name: "example", IsEnabled: true, Config: b}
}

func (f *ga4StoredConfig) Create(_ context.Context, d *client.Destination) (*client.Destination, error) {
	f.config = map[string]any{}
	_ = json.Unmarshal(d.Config, &f.config)
	return f.destination(), nil
}

func (f *ga4StoredConfig) Get(context.Context, string) (*client.Destination, error) {
	return f.destination(), nil
}

func (f *ga4StoredConfig) Update(_ context.Context, d *client.Destination) (*client.Destination, error) {
	return f.Create(context.Background(), d)
}

func (f *ga4StoredConfig) Delete(context.Context, string) error { return nil }

// The dashboard stores extendPageViewParams per platform. Reading what it saves must not fail the plan.
func TestDestinationGoogleAnalytics4ExtendPageViewParamsFromDashboard(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stored any
		config string
	}{
		{"checkbox never touched", map[string]any{}, ""},
		{"checkbox off", map[string]any{"web": false}, ""},
		{"checkbox on", map[string]any{"web": true}, "extend_page_view_params = true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &ga4StoredConfig{}
			hcl := `
resource "rudderstack_destination_google_analytics4" "example" {
  name = "example"
  config {
    api_secret     = "..."
    client_type    = "gtag"
    measurement_id = "G-000000"
    ` + tc.config + `
  }
}`
			resource.UnitTest(t, resource.TestCase{
				ProviderFactories: map[string]func() (*schema.Provider, error){
					"rudderstack": func() (*schema.Provider, error) {
						return rudderstack.NewWithConfigureClientFunc(func(context.Context, *schema.ResourceData) (*rudderstack.Client, diag.Diagnostics) {
							return &rudderstack.Client{Destinations: api}, nil
						}), nil
					},
				},
				Steps: []resource.TestStep{
					{Config: hcl},
					{PreConfig: func() { api.config["extendPageViewParams"] = tc.stored }, Config: hcl, PlanOnly: true},
				},
			})
		})
	}
}

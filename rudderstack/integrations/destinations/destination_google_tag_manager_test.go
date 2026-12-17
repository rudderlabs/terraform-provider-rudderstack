package destinations_test

import (
	"testing"

	acc "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/acc"
	cmt "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/cm"
	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

var googleTagManagerTestConfigs = []c.TestConfig{
	{
		TerraformCreate: `
				container_id = "GTM-000000"
			`,
		APICreate: `{
				"containerID": "GTM-000000",
				"serverUrlIntegrity": {"web": ""}
			}`,
		TerraformUpdate: `
				container_id = "GTM-000000"

				server_url = "https://example.com"
					server_url_integrity {
						web = "sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
					}
			
				use_native_sdk {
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
				}
			`,
		APIUpdate: `{
				"containerID": "GTM-000000",
				"serverUrl": "https://example.com",
					"serverUrlIntegrity": {"web": "sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"},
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
					]
				}
			}`,
	},
}

func TestDestinationResourceGoogleTagManager(t *testing.T) {
	cmt.AssertDestination(t, "google_tag_manager", googleTagManagerTestConfigs)
}

func TestAccDestinationGoogleTagManager(t *testing.T) {
	acc.AccAssertDestination(t, "google_tag_manager", googleTagManagerTestConfigs)
}

func TestAccDestinationGoogleTagManagerScriptIntegrityRemoval(t *testing.T) {
	const hash = "sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	base := "container_id = \"GTM-000000\""
	acc.AccAssertDestinationIntegrityRemoval(t, "google_tag_manager", base+"\n"+"server_url_integrity { web = \""+hash+"\" }", base, `{"serverUrlIntegrity":{"web":""}}`)
}

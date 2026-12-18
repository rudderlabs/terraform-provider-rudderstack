package destinations_test

import (
	"testing"

	acc "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/acc"
	cmt "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/cm"
	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

var qualtricsTestConfigs = []c.TestConfig{
	{
		TerraformCreate: `
				project_id = "ZN_abcDEF123456789"
				brand_id = "b-id"
				use_native_sdk {
					web = true
				}
			`,
		APICreate: `{
				"projectId": "ZN_abcDEF123456789",
				"brandId": "b-id",
				"useNativeSDK": {
					"web": true
				}
			}`,
		TerraformUpdate: `
				project_id = "ZN_abcDEF123456789"
				brand_id = "b-id"

				enable_generic_page_title = true
				use_native_sdk {
					ios = true
				}
           
				event_filtering {
					blacklist = [ "one", "two", "three" ]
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
				}
			`,
		APIUpdate: `{
				"projectId": "ZN_abcDEF123456789",
				"brandId": "b-id",
				"eventFilteringOption": "blacklistedEvents",
				"blacklistedEvents": [
					{"eventName": "one"},
					{"eventName": "two"},
					{"eventName": "three"}
				],
				"useNativeSDK":{"ios":true},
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
					]
				},
				"enableGenericPageTitle":{"web":true}
			}`,
	},
}

func TestDestinationResourceQualtrics(t *testing.T) {
	cmt.AssertDestination(t, "qualtrics", qualtricsTestConfigs)
}

func TestAccDestinationQualtrics(t *testing.T) {
	acc.AccAssertDestination(t, "qualtrics", qualtricsTestConfigs)
}

package rudderstack

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/integrations/destinations"
)

func TestResourceDestinationConfigDiffHook(t *testing.T) {
	validationErr := errors.New("config validation failed")
	called := false
	_, consentSchema := destinations.GetConfigMetaForGenericConsentManagement([]string{"web"})
	cm := configs.ConfigMeta{
		ConfigSchema: consentSchema,
		ValidateConfigDiff: func(config interface{}, valueKnown func(string) bool) error {
			called = true
			cfg, ok := config.(map[string]interface{})
			require.True(t, ok)
			require.Equal(t, "value", cfg["test_field"])
			require.True(t, valueKnown("config.0.test_field"))
			return validationErr
		},
	}
	cm.ConfigSchema["test_field"] = &schema.Schema{Type: schema.TypeString, Optional: true}

	provider := func(meta configs.ConfigMeta) map[string]func() (*schema.Provider, error) {
		return map[string]func() (*schema.Provider, error){
			"rudderstack": func() (*schema.Provider, error) {
				return &schema.Provider{
					ResourcesMap: map[string]*schema.Resource{"rudderstack_destination_test": resourceDestination(meta)},
				}, nil
			},
		}
	}
	config := `resource "rudderstack_destination_test" "example" {
		name = "example"
		config { test_field = "value" }
	}`
	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: provider(cm),
		Steps:             []resource.TestStep{{Config: config, PlanOnly: true, ExpectError: regexp.MustCompile(validationErr.Error())}},
	})
	require.True(t, called)

	// With a consent block present, both validators must still run.
	called = false
	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: provider(cm),
		Steps: []resource.TestStep{{
			Config: `resource "rudderstack_destination_test" "example" {
				name = "example"
				config {
					test_field = "value"
					consent_management {
						web = [{ provider = "oneTrust", consents = ["a"], resolution_strategy = "" }]
					}
				}
			}`,
			PlanOnly: true, ExpectError: regexp.MustCompile(validationErr.Error()),
		}},
	})
	require.True(t, called)

	// An unset hook must not affect other destinations.
	cm.ValidateConfigDiff = nil
	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: provider(cm),
		Steps:             []resource.TestStep{{Config: config, PlanOnly: true, ExpectNonEmptyPlan: true}},
	})

	// SkipConfig never invokes destination-specific validation.
	cm.SkipConfig = true
	cm.ValidateConfigDiff = func(interface{}, func(string) bool) error { return validationErr }
	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: provider(cm),
		Steps:             []resource.TestStep{{Config: `resource "rudderstack_destination_test" "example" { name = "example" }`, PlanOnly: true, ExpectNonEmptyPlan: true}},
	})
}

func TestResourceDestinationCustomerIOConditionalPlanValidation(t *testing.T) {
	cm := configs.Destinations.Entries()["customerio"]
	providerFactories := map[string]func() (*schema.Provider, error){
		"rudderstack": func() (*schema.Provider, error) {
			return &schema.Provider{
				ResourcesMap: map[string]*schema.Resource{"rudderstack_destination_customerio": resourceDestination(cm)},
			}, nil
		},
	}
	for _, tc := range []struct {
		name      string
		setup     bool
		siteID    string
		apiKey    string
		webMode   string
		sdk       string
		writeKey  string
		wantError string
	}{
		{name: "web device v2 without credentials", webMode: `connection_mode { web = "device" }`, sdk: `sdk_version { web = "v2" }`, writeKey: `write_key { web = "write" }`},
		{name: "web device v2 missing write key", webMode: `connection_mode { web = "device" }`, sdk: `sdk_version { web = "v2" }`, wantError: "write_key.web is required"},
		{name: "computed site ID", setup: true, siteID: `site_id = rudderstack_destination_customerio.source.id`, apiKey: `api_key = "api"`},
		{name: "computed API key", setup: true, siteID: `site_id = "site"`, apiKey: `api_key = rudderstack_destination_customerio.source.id`},
		{name: "computed write key", setup: true, webMode: `connection_mode { web = "device" }`, sdk: `sdk_version { web = "v2" }`, writeKey: `write_key { web = rudderstack_destination_customerio.source.id }`},
		{name: "computed SDK condition", setup: true, webMode: `connection_mode { web = "device" }`, sdk: `sdk_version { web = rudderstack_destination_customerio.source.id }`, writeKey: `write_key { web = "write" }`},
		{name: "computed web mode condition", setup: true, webMode: `connection_mode { web = rudderstack_destination_customerio.source.id }`, sdk: `sdk_version { web = "v2" }`, writeKey: `write_key { web = "write" }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setup := ""
			if tc.setup {
				setup = `resource "rudderstack_destination_customerio" "source" {
					name = "source"
					config {
						site_id = "site"
						api_key = "api"
					}
				}`
			}
			step := resource.TestStep{
				Config: setup + `
				resource "rudderstack_destination_customerio" "example" {
					name = "example"
					config {
						` + tc.siteID + `
						` + tc.apiKey + `
						` + tc.webMode + `
						` + tc.sdk + `
						` + tc.writeKey + `
					}
				}`,
				PlanOnly: true,
			}
			if tc.wantError != "" {
				step.ExpectError = regexp.MustCompile(tc.wantError)
			} else {
				step.ExpectNonEmptyPlan = true
			}
			resource.UnitTest(t, resource.TestCase{
				ProviderFactories: providerFactories,
				Steps:             []resource.TestStep{step},
			})
		})
	}
}

func TestResourceDestinationConsentManagementDuplicateProvider(t *testing.T) {
	_, consentSchema := destinations.GetConfigMetaForGenericConsentManagement([]string{"web", "android"})

	cm := configs.ConfigMeta{
		APIType:      "TEST",
		ConfigSchema: consentSchema,
	}

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: map[string]func() (*schema.Provider, error){
			"rudderstack": func() (*schema.Provider, error) {
				return &schema.Provider{
					ConfigureContextFunc: func(_ context.Context, _ *schema.ResourceData) (interface{}, diag.Diagnostics) {
						return nil, nil
					},
					ResourcesMap: map[string]*schema.Resource{
						"rudderstack_destination_test": resourceDestination(cm),
					},
				}, nil
			},
		},
		Steps: []resource.TestStep{
			{
				PlanOnly: true,
				Config: `
					resource "rudderstack_destination_test" "example" {
						name = "test-destination"

						config {
							consent_management {
								web = [
									{
										provider = "oneTrust"
										consents = ["a"]
										resolution_strategy = ""
									},
									{
										provider = "oneTrust"
										consents = ["b"]
										resolution_strategy = ""
									}
								]
							}
						}
					}
				`,
				ExpectError: regexp.MustCompile(`duplicate consent_management provider "oneTrust" configured for source type "web"`),
			},
		},
	})
}

func TestResourceDestinationConsentManagementRejectsEmptyConsents(t *testing.T) {
	_, consentSchema := destinations.GetConfigMetaForGenericConsentManagement([]string{"web", "android"})

	cm := configs.ConfigMeta{
		APIType:      "TEST",
		ConfigSchema: consentSchema,
	}

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: map[string]func() (*schema.Provider, error){
			"rudderstack": func() (*schema.Provider, error) {
				return &schema.Provider{
					ConfigureContextFunc: func(_ context.Context, _ *schema.ResourceData) (interface{}, diag.Diagnostics) {
						return nil, nil
					},
					ResourcesMap: map[string]*schema.Resource{
						"rudderstack_destination_test": resourceDestination(cm),
					},
				}, nil
			},
		},
		Steps: []resource.TestStep{
			{
				PlanOnly: true,
				Config: `
					resource "rudderstack_destination_test" "example" {
						name = "test-destination"

						config {
							consent_management {
								web = [
									{
										provider = "oneTrust"
										consents = []
										resolution_strategy = ""
									}
								]
							}
						}
					}
				`,
				ExpectError: regexp.MustCompile(`consents requires 1 item\s+minimum`),
			},
		},
	})
}

func TestResourceDestinationConsentManagementRejectsBlankConsentValue(t *testing.T) {
	_, consentSchema := destinations.GetConfigMetaForGenericConsentManagement([]string{"web", "android"})

	cm := configs.ConfigMeta{
		APIType:      "TEST",
		ConfigSchema: consentSchema,
	}

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: map[string]func() (*schema.Provider, error){
			"rudderstack": func() (*schema.Provider, error) {
				return &schema.Provider{
					ConfigureContextFunc: func(_ context.Context, _ *schema.ResourceData) (interface{}, diag.Diagnostics) {
						return nil, nil
					},
					ResourcesMap: map[string]*schema.Resource{
						"rudderstack_destination_test": resourceDestination(cm),
					},
				}, nil
			},
		},
		Steps: []resource.TestStep{
			{
				PlanOnly: true,
				Config: `
					resource "rudderstack_destination_test" "example" {
						name = "test-destination"

						config {
							consent_management {
								web = [
									{
										provider = "oneTrust"
										consents = ["   "]
										resolution_strategy = ""
									}
								]
							}
						}
					}
				`,
				ExpectError: regexp.MustCompile(`empty string or whitespace`),
			},
		},
	})
}

func TestResourceDestinationConsentManagementAllowsDistinctAndPerSourceType(t *testing.T) {
	_, consentSchema := destinations.GetConfigMetaForGenericConsentManagement([]string{"web", "android"})

	cm := configs.ConfigMeta{
		APIType:      "TEST",
		ConfigSchema: consentSchema,
	}

	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: map[string]func() (*schema.Provider, error){
			"rudderstack": func() (*schema.Provider, error) {
				return &schema.Provider{
					ConfigureContextFunc: func(_ context.Context, _ *schema.ResourceData) (interface{}, diag.Diagnostics) {
						return nil, nil
					},
					ResourcesMap: map[string]*schema.Resource{
						"rudderstack_destination_test": resourceDestination(cm),
					},
				}, nil
			},
		},
		Steps: []resource.TestStep{
			{
				PlanOnly: true,
				Config: `
					resource "rudderstack_destination_test" "example" {
						name = "test-destination"

						config {
							consent_management {
								web = [
									{
										provider = "oneTrust"
										consents = ["a"]
										resolution_strategy = ""
									},
									{
										provider = "ketch"
										consents = ["b"]
										resolution_strategy = ""
									}
								]
								android = [
									{
										provider = "oneTrust"
										consents = ["c"]
										resolution_strategy = ""
									}
								]
							}
						}
					}
				`,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestPopulateDestinationFromState_SetsVersionFromConfigMeta(t *testing.T) {
	cm := configs.ConfigMeta{
		APIType:    "TEST",
		Version:    2,
		SkipConfig: true,
	}

	d := schema.TestResourceDataRaw(t, resourceDestinationSchema(cm), map[string]interface{}{
		"name":    "test-destination",
		"enabled": true,
	})

	destination := &client.Destination{}
	require.NoError(t, populateDestinationFromState(cm, destination, d))

	assert.Equal(t, "TEST", destination.Type)
	assert.Equal(t, int64(2), destination.Version)
}

func TestPopulateDestinationFromState_NoVersionSetsZero(t *testing.T) {
	// A destination registered without an explicit Version can't actually
	// exist in the real Destinations registry (Register panics on Version==0,
	// see rudderstack/configs/registries.go), but populateDestinationFromState
	// itself has no opinion on that — it just forwards cm.Version verbatim.
	// This documents that behavior for a directly-constructed ConfigMeta, as
	// used by other tests in this file (e.g. consent-management tests above).
	cm := configs.ConfigMeta{
		APIType:    "TEST",
		SkipConfig: true,
	}

	d := schema.TestResourceDataRaw(t, resourceDestinationSchema(cm), map[string]interface{}{
		"name":    "test-destination",
		"enabled": true,
	})

	destination := &client.Destination{}
	require.NoError(t, populateDestinationFromState(cm, destination, d))

	assert.Equal(t, int64(0), destination.Version)
}

// The backend redacts Sensitive fields from responses. storeDestinationToState
// must keep the secret already in state rather than clear it, else the field
// shows perpetual plan drift.
func TestStoreDestinationToState_PreservesRedactedSecret(t *testing.T) {
	cm := configs.ConfigMeta{
		APIType: "TEST",
		ConfigSchema: map[string]*schema.Schema{
			"api_key":    {Type: schema.TypeString, Optional: true},
			"api_secret": {Type: schema.TypeString, Optional: true, Sensitive: true},
		},
		Properties: []configs.ConfigProperty{
			configs.Simple("apiKey", "api_key"),
			configs.Simple("apiSecret", "api_secret"),
		},
	}

	d := schema.TestResourceDataRaw(t, resourceDestinationSchema(cm), map[string]interface{}{
		"name":    "test-destination",
		"enabled": true,
		"config": []interface{}{
			map[string]interface{}{"api_key": "pub", "api_secret": "shh"},
		},
	})

	// Simulate a redacted response: apiSecret absent, apiKey present.
	dest := &client.Destination{ID: "d1", Name: "test-destination", Config: json.RawMessage(`{"apiKey":"pub"}`)}
	require.NoError(t, storeDestinationToState(cm, dest, d))

	assert.Equal(t, "shh", d.Get("config.0.api_secret"), "redacted secret must be preserved from state")
	assert.Equal(t, "pub", d.Get("config.0.api_key"))
}

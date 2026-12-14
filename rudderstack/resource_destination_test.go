package rudderstack

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/integrations/destinations"
)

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

// recordingDestinations stores what Create sends and serves it from Get.
type recordingDestinations struct {
	DestinationsService
	stored *client.Destination
}

func (r *recordingDestinations) Create(_ context.Context, d *client.Destination) (*client.Destination, error) {
	created := *d
	created.ID = "dst-1"
	r.stored = &created
	return &created, nil
}

func (r *recordingDestinations) Get(_ context.Context, _ string) (*client.Destination, error) {
	return r.stored, nil
}

func (r *recordingDestinations) Delete(_ context.Context, _ string) error { return nil }

func TestResourceDestinationRead_RejectsOtherDefinitionVersion(t *testing.T) {
	cm := configs.ConfigMeta{
		APIType:      "TEST",
		Version:      1,
		ConfigSchema: map[string]*schema.Schema{"api_key": {Type: schema.TypeString, Optional: true}},
		Properties:   []configs.ConfigProperty{configs.Simple("apiKey", "api_key")},
	}

	for _, tc := range []struct {
		name          string
		remoteType    string
		remoteVersion int64
		wantErr       string
	}{
		{name: "same definition", remoteType: "TEST", remoteVersion: 1},
		{name: "upgraded to another version", remoteType: "TEST", remoteVersion: 2, wantErr: `is "TEST" version 2, but this resource manages "TEST" version 1`},
		{name: "another type on the same version", remoteType: "OTHER", remoteVersion: 1, wantErr: `is "OTHER" version 1, but this resource manages "TEST" version 1`},
		{name: "type and version omitted by the backend", remoteType: "", remoteVersion: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &Client{Destinations: &recordingDestinations{stored: &client.Destination{
				ID: "dst-1", Type: tc.remoteType, Version: tc.remoteVersion, Name: "n", Config: json.RawMessage(`{"apiKey":"k"}`),
			}}}

			d := schema.TestResourceDataRaw(t, resourceDestinationSchema(cm), map[string]interface{}{"name": "n"})
			d.SetId("dst-1")
			diags := resourceDestinationRead(cm)(context.Background(), d, m)
			assert.Equal(t, "dst-1", d.Id(), "the ID must never be cleared: that would plan a duplicate create")

			imported := schema.TestResourceDataRaw(t, resourceDestinationSchema(cm), map[string]interface{}{})
			imported.SetId("dst-1")
			_, importErr := resourceDestinationImportState(cm)(context.Background(), imported, m)

			if tc.wantErr == "" {
				require.False(t, diags.HasError(), "%v", diags)
				require.NoError(t, importErr)
				assert.Equal(t, "k", d.Get("config.0.api_key"))
				return
			}
			require.True(t, diags.HasError())
			assert.Contains(t, diags[0].Summary, tc.wantErr)
			require.Error(t, importErr)
			assert.Contains(t, importErr.Error(), "could not import destination: "+diags[0].Summary)
		})
	}
}

// NormalizeConfig sees the raw HCL config, so it can drop attributes the user
// omitted (d.Get reports them as zero values). ValidateConfig must run on the
// normalized config at plan time, and the API payload must be built from it.
func TestResourceDestinationConfigHooks(t *testing.T) {
	cm := configs.ConfigMeta{
		APIType: "TEST",
		Version: 1,
		ConfigSchema: map[string]*schema.Schema{
			"note": {Type: schema.TypeString, Optional: true},
			"tags": {Type: schema.TypeList, Optional: true, Elem: &schema.Schema{Type: schema.TypeString}},
		},
		Properties: []configs.ConfigProperty{configs.Simple("note", "note"), configs.Simple("tags", "tags")},
		NormalizeConfig: func(config map[string]interface{}, block cty.Value) map[string]interface{} {
			if block.IsNull() || !block.IsKnown() {
				return config
			}
			out := map[string]interface{}{}
			for key, value := range config {
				if !block.GetAttr(key).IsNull() {
					out[key] = value
				}
			}
			return out
		},
		ValidateConfig: func(config map[string]interface{}, known func(string) bool) error {
			if _, ok := config["note"]; !ok && known("note") {
				return fmt.Errorf("note must be set")
			}
			return nil
		},
	}

	destinations := &recordingDestinations{}
	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: map[string]func() (*schema.Provider, error){
			"rudderstack": func() (*schema.Provider, error) {
				return &schema.Provider{
					ConfigureContextFunc: func(_ context.Context, _ *schema.ResourceData) (interface{}, diag.Diagnostics) {
						return &Client{Destinations: destinations}, nil
					},
					ResourcesMap: map[string]*schema.Resource{"rudderstack_destination_test": resourceDestination(cm)},
				}, nil
			},
		},
		Steps: []resource.TestStep{
			{
				// d.Get reports note = "", which only the raw config shows as omitted.
				Config: `
					resource "rudderstack_destination_test" "example" {
						name = "test-destination"
						config {
							tags = ["a"]
						}
					}
				`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("note must be set"),
			},
			{
				Config: `
					resource "rudderstack_destination_test" "example" {
						name = "test-destination"
						config {
							note = "x"
						}
					}
				`,
				Check: func(_ *terraform.State) error {
					// Without NormalizeConfig the omitted list would be sent as "tags": [].
					if got := string(destinations.stored.Config); got != `{"note":"x"}` {
						return fmt.Errorf("API config = %s, want {\"note\":\"x\"}", got)
					}
					return nil
				},
			},
		},
	})
}

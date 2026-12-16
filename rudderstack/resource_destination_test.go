package rudderstack

import (
	"context"
	"encoding/json"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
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

func destinationImportConfigMeta(apiType string, version int) configs.ConfigMeta {
	return configs.ConfigMeta{
		APIType: apiType,
		Version: version,
		ConfigSchema: map[string]*schema.Schema{
			"endpoint": {Type: schema.TypeString, Optional: true},
		},
		Properties: []configs.ConfigProperty{configs.Simple("endpoint", "endpoint")},
	}
}

func TestResourceDestinationImportThenUpdate(t *testing.T) {
	// Not HTTP v2: its override handling needs the raw HCL config that a real apply supplies.
	cm := destinationImportConfigMeta("EXAMPLE", 2)
	service := &destinationImportTestService{}
	service.On("Get", mock.Anything, "some-id").Return(&client.Destination{
		ID: "some-id", Type: "EXAMPLE", Version: 2, Name: "imported", IsEnabled: true,
	}, nil).Once() // Import read; the definition guard runs inside it.
	service.On("Update", mock.Anything, mock.MatchedBy(func(dest *client.Destination) bool {
		return dest.ID == "some-id" && dest.Type == "EXAMPLE" && dest.Version == 2 &&
			dest.Name == "updated" && !dest.IsEnabled
	})).Return(&client.Destination{ID: "some-id"}, nil).Once()
	service.On("Get", mock.Anything, "some-id").Return(&client.Destination{
		ID: "some-id", Type: "EXAMPLE", Version: 2, Name: "updated", IsEnabled: false,
	}, nil).Once() // Post-update read.

	d := schema.TestResourceDataRaw(t, resourceDestinationSchema(cm), map[string]interface{}{"name": "imported"})
	d.SetId("some-id")
	c := &Client{Destinations: service}
	states, err := resourceDestination(cm).Importer.StateContext(context.Background(), d, c)
	require.NoError(t, err)
	require.Equal(t, []*schema.ResourceData{d}, states)
	assert.Equal(t, "imported", d.Get("name"))

	require.NoError(t, d.Set("name", "updated"))
	require.NoError(t, d.Set("enabled", false))
	diagnostics := resourceDestination(cm).UpdateContext(context.Background(), d, c)
	require.False(t, diagnostics.HasError(), "%v", diagnostics)
	assert.Equal(t, "some-id", d.Id())
	assert.Equal(t, "updated", d.Get("name"))
	assert.Equal(t, false, d.Get("enabled"))
	service.AssertExpectations(t)
}

type destinationImportTestService struct{ mock.Mock }

func (s *destinationImportTestService) Get(ctx context.Context, id string) (*client.Destination, error) {
	args := s.Called(ctx, id)
	return args.Get(0).(*client.Destination), args.Error(1)
}

func (s *destinationImportTestService) Create(ctx context.Context, d *client.Destination) (*client.Destination, error) {
	args := s.Called(ctx, d)
	return args.Get(0).(*client.Destination), args.Error(1)
}

func (s *destinationImportTestService) Update(ctx context.Context, d *client.Destination) (*client.Destination, error) {
	args := s.Called(ctx, d)
	return args.Get(0).(*client.Destination), args.Error(1)
}

func (s *destinationImportTestService) Delete(ctx context.Context, id string) error {
	return s.Called(ctx, id).Error(0)
}

// The API returns HTTP v2 headers in plain text, so a header changed outside
// Terraform must reach state and show up in the plan rather than be masked.
func TestStoreHTTPV2DestinationReadsHeadersFromAPI(t *testing.T) {
	cm := configs.Destinations.Entries()["http_v2"]
	d := schema.TestResourceDataRaw(t, resourceDestinationSchema(cm), map[string]interface{}{
		"name":   "http-test",
		"config": []interface{}{map[string]interface{}{"headers": []interface{}{map[string]interface{}{"to": "x-origin", "from": "terraform"}}}},
	})
	remote := &client.Destination{ID: "id", Name: "http-test", Config: json.RawMessage(`{"headers":[{"to":"x-origin","from":"changed-in-ui"}]}`)}
	require.NoError(t, storeDestinationToState(cm, remote, d))
	headers := d.Get("config.0.headers").([]interface{})
	require.Len(t, headers, 1)
	assert.Equal(t, "changed-in-ui", headers[0].(map[string]interface{})["from"])
}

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

// getOnlyDestinations serves one destination from Get; other methods are unused.
type getOnlyDestinations struct {
	DestinationsService
	destination *client.Destination
}

func (g getOnlyDestinations) Get(_ context.Context, _ string) (*client.Destination, error) {
	return g.destination, nil
}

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
			m := &Client{Destinations: getOnlyDestinations{destination: &client.Destination{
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


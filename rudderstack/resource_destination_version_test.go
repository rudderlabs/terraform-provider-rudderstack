package rudderstack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

type versionedDestinationService struct {
	destination *client.Destination
	err         error
}

func (s versionedDestinationService) Get(_ context.Context, _ string) (*client.Destination, error) {
	return s.destination, s.err
}
func (versionedDestinationService) Create(_ context.Context, _ *client.Destination) (*client.Destination, error) {
	return nil, errors.New("unexpected create")
}
func (versionedDestinationService) Update(_ context.Context, _ *client.Destination) (*client.Destination, error) {
	return nil, errors.New("unexpected update")
}
func (versionedDestinationService) Delete(_ context.Context, _ string) error {
	return errors.New("unexpected delete")
}

func TestZendeskDefinitionReadAndImport(t *testing.T) {
	for _, tc := range []struct {
		name       string
		resource   int
		remoteType string
		remoteVer  int64
		wantError  bool
	}{
		{"v2", 2, "ZENDESK", 2, false},
		{"v1", 1, "ZENDESK", 1, false},
		{"v2 rejects v1", 2, "ZENDESK", 1, true},
		{"v2 rejects newer", 2, "ZENDESK", 3, true},
		{"v2 rejects missing version", 2, "ZENDESK", 0, true},
		{"v2 rejects another type", 2, "OTHER", 2, true},
		{"v2 rejects missing type", 2, "", 2, true},
		{"v1 rejects upgraded v2", 1, "ZENDESK", 2, true},
		{"v1 tolerates missing version on read", 1, "ZENDESK", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cm := configs.ConfigMeta{APIType: "ZENDESK", Version: tc.resource, ConfigSchema: map[string]*schema.Schema{
				"rudder_account_id": {Type: schema.TypeString, Optional: true},
			}}
			remote := &client.Destination{ID: "dest-id", Type: tc.remoteType, Version: tc.remoteVer, Name: "remote", Config: json.RawMessage(`{}`)}
			cl := &Client{Destinations: versionedDestinationService{destination: remote}}
			for _, op := range []string{"read", "import"} {
				t.Run(op, func(t *testing.T) {
					d := schema.TestResourceDataRaw(t, resourceDestinationSchema(cm), map[string]interface{}{"name": "before"})
					d.SetId("dest-id")
					var err error
					if op == "read" {
						diags := resourceDestinationRead(cm)(context.Background(), d, cl)
						if diags.HasError() {
							err = errors.New(diags[0].Summary)
						}
					} else {
						_, err = resourceDestinationImportState(cm)(context.Background(), d, cl)
					}
					wantError := tc.wantError && !(op == "read" && tc.name == "v1 tolerates missing version on read")
					if wantError {
						require.Error(t, err)
						for _, text := range []string{"dest-id", "ZENDESK", fmt.Sprint(tc.remoteVer), fmt.Sprint(tc.resource), "terraform import"} {
							require.Contains(t, err.Error(), text)
						}
						require.Equal(t, "before", d.Get("name"))
					} else {
						require.NoError(t, err)
						require.Equal(t, "remote", d.Get("name"))
					}
					require.Equal(t, "dest-id", d.Id())
				})
			}
		})
	}
}

func TestOtherDestinationDefinitionReadAndImport(t *testing.T) {
	cm := configs.ConfigMeta{APIType: "HTTP", Version: 2, ConfigSchema: map[string]*schema.Schema{
		"key": {Type: schema.TypeString, Optional: true},
	}}
	for _, tc := range []struct {
		name       string
		remoteType string
		remoteVer  int64
		wantError  bool
	}{
		{"matching v2", "HTTP", 2, false},
		{"wrong type", "ZENDESK", 2, true},
		{"old version", "HTTP", 1, true},
		{"missing version", "HTTP", 0, true},
	} {
		for _, importing := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/import=%t", tc.name, importing), func(t *testing.T) {
				remote := &client.Destination{ID: "dest-id", Type: tc.remoteType, Version: tc.remoteVer, Name: "remote", Config: json.RawMessage(`{}`)}
				cl := &Client{Destinations: versionedDestinationService{destination: remote}}
				d := schema.TestResourceDataRaw(t, resourceDestinationSchema(cm), map[string]interface{}{"name": "before"})
				d.SetId("dest-id")
				var err error
				if importing {
					_, err = resourceDestinationImportState(cm)(context.Background(), d, cl)
				} else if diags := resourceDestinationRead(cm)(context.Background(), d, cl); diags.HasError() {
					err = errors.New(diags[0].Summary)
				}
				if tc.wantError {
					require.ErrorContains(t, err, "expected (\"HTTP\", 2)")
					require.Equal(t, "before", d.Get("name"))
				} else {
					require.NoError(t, err)
					require.Equal(t, "remote", d.Get("name"))
				}
				require.Equal(t, "dest-id", d.Id())
			})
		}
	}
}

func TestZendeskReadMissingDestination(t *testing.T) {
	cm := configs.ConfigMeta{APIType: "ZENDESK", Version: 2}
	d := schema.TestResourceDataRaw(t, resourceDestinationSchema(cm), nil)
	d.SetId("missing-id")
	cl := &Client{Destinations: versionedDestinationService{err: &client.APIError{HTTPStatusCode: 404}}}
	diags := resourceDestinationRead(cm)(context.Background(), d, cl)
	require.False(t, diags.HasError())
	require.Empty(t, d.Id())
}

func TestZendeskImportMissingDestination(t *testing.T) {
	cm := configs.ConfigMeta{APIType: "ZENDESK", Version: 2, ConfigSchema: map[string]*schema.Schema{
		"rudder_account_id": {Type: schema.TypeString, Optional: true},
	}}
	d := schema.TestResourceDataRaw(t, resourceDestinationSchema(cm), nil)
	d.SetId("missing-id")
	cl := &Client{Destinations: versionedDestinationService{err: &client.APIError{HTTPStatusCode: 404}}}
	states, err := resourceDestinationImportState(cm)(context.Background(), d, cl)
	require.Error(t, err)
	require.Nil(t, states)
	require.True(t, strings.Contains(err.Error(), "destination not found"))
	require.Empty(t, d.Id())
}

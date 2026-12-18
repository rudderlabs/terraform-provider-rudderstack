package destinations_test

import (
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	acc "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/acc"
	cmt "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/cm"
	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/integrations/destinations"
)

var httpV2TestConfigs = []c.TestConfig{{
	TerraformCreate: `
		api_url = "https://example.com/events"
		authentication_enabled = false
		method = "POST"
		format = "JSON"
		max_batch_size = "50"
		supported_message_types = ["track", "identify"]
		request_body_template = "$$.events"
	`,
	APICreate: `{
		"apiUrl":"https://example.com/events",
		"authenticationEnabled":false,
		"method":"POST",
		"format":"JSON",
		"maxBatchSize":"50",
		"supportedMessageTypes":["track","identify"],
		"requestBodyTemplate":"$$.events"
	}`,
	TerraformUpdate: `
		api_url = "https://example.com/events"
		authentication_enabled = false
		method = "PATCH"
		format = "XML"
		max_batch_size = "10"
		supported_message_types = ["track", "page"]
		request_body_template = "{'events': $$.events}"
		path_params = [{path = "v2"}, {path = "events"}]
		query_params = [{to = "region", from = "west"}]
		headers = [{to = "x-origin", from = "rudderstack"}]
		event_overrides {
			name = "orders"
			events = ["Order Placed"]
			request_body_template = "{'order': $$.events}"
		}
		event_overrides {
			name = "users"
			events = ["User Created"]
			path_params = [{path = "users"}]
			query_params = [{to = "source", from = "web"}]
			max_batch_size = "5"
		}
		connection_mode { web = "cloud" }
		consent_management {
			web = [{provider = "custom", resolution_strategy = "and", consents = ["marketing"]}]
		}
	`,
	APIUpdate: `{
		"apiUrl":"https://example.com/events",
		"authenticationEnabled":false,
		"method":"PATCH",
		"format":"XML",
		"maxBatchSize":"10",
		"supportedMessageTypes":["track","page"],
		"requestBodyTemplate":"{'events': $$.events}",
		"pathParams":[{"path":"v2"},{"path":"events"}],
		"queryParams":[{"to":"region","from":"west"}],
		"headers":[{"to":"x-origin","from":"rudderstack"}],
		"eventOverrides":[
			{"name":"orders","events":["Order Placed"],"requestBodyTemplate":"{'order': $$.events}"},
			{"name":"users","events":["User Created"],"pathParams":[{"path":"users"}],"queryParams":[{"to":"source","from":"web"}],"maxBatchSize":"5"}
		],
		"connectionMode":{"web":"cloud"},
		"consentManagement":{"web":[{"provider":"custom","resolutionStrategy":"and","consents":[{"consent":"marketing"}]}]}
	}`,
}}

func TestDestinationResourceHTTPV2(t *testing.T) {
	cmt.AssertDestination(t, "http_v2", httpV2TestConfigs)
}

// Exercise authenticated writes with a mock: live E2E cannot reference an account
// that has not been provisioned in the workspace.
func TestDestinationResourceHTTPV2WithAccount(t *testing.T) {
	cfg := httpV2TestConfigs[0]
	cfg.TerraformUpdate = strings.Replace(cfg.TerraformUpdate, "authentication_enabled = false", "authentication_enabled = true\n\t\trudder_account_id = \"account-123\"", 1)
	cfg.APIUpdate = strings.Replace(cfg.APIUpdate, `"authenticationEnabled":false`, `"authenticationEnabled":true,"rudderAccountId":"account-123"`, 1)
	cmt.AssertDestination(t, "http_v2", []c.TestConfig{cfg})
}

func TestAccDestinationHttpV2(t *testing.T) {
	acc.AccAssertDestination(t, "http_v2", httpV2TestConfigs)
}

func TestHTTPV2ConfigSchema(t *testing.T) {
	cm := c.Destinations.Entries()["http_v2"]
	assert.Equal(t, "HTTP", cm.APIType)
	assert.Equal(t, 2, cm.Version)
	for _, key := range []string{"api_url", "authentication_enabled", "method", "format", "supported_message_types", "request_body_template"} {
		require.True(t, cm.ConfigSchema[key].Required, key)
	}
	for _, key := range []string{"auth", "bearer_token", "username", "password", "api_key_name", "api_key_value", "warehouse", "one_trust_cookie_categories", "ketch_consent_purposes"} {
		_, exists := cm.ConfigSchema[key]
		assert.False(t, exists, key)
	}
	// The API returns headers in plain text, so they must not be restored from state.
	assert.False(t, cm.ConfigSchema["headers"].Sensitive)
	assert.NotContains(t, cm.SensitiveConfigPaths(), "headers")
	for _, key := range []string{"headers", "query_params"} {
		assert.True(t, cm.ConfigSchema[key].Elem.(*schema.Resource).Schema["from"].Required, key)
	}
	assert.True(t, cm.ConfigSchema["path_params"].Elem.(*schema.Resource).Schema["path"].Required)
	_, errs := cm.ConfigSchema["rudder_account_id"].ValidateFunc("", "rudder_account_id")
	assert.Empty(t, errs, "empty rudder_account_id must be accepted when authentication is disabled")
	mode := cm.ConfigSchema["connection_mode"].Elem.(*schema.Resource).Schema
	_, hasWarehouse := mode["warehouse"]
	assert.False(t, hasWarehouse)
}

func TestHTTPV2OverridePresenceAndClearing(t *testing.T) {
	cm := c.Destinations.Entries()["http_v2"]
	api := `{"eventOverrides":[{"name":"clear","events":["Order Placed"],"pathParams":[],"queryParams":[]},{"name":"query","events":["User Created"],"queryParams":[{"to":"source","from":"web"}]}]}`
	state, err := cm.APIToState(api)
	require.NoError(t, err)
	assert.JSONEq(t, `{"event_overrides":[{"name":"clear","events":["Order Placed"],"path_params":[],"query_params":[]},{"name":"query","events":["User Created"],"query_params":[{"to":"source","from":"web"}]}]}`, state)
	rebuilt, err := cm.StateToAPI(state)
	require.NoError(t, err)
	assert.JSONEq(t, api, rebuilt)

	// The SDK fills in absent optional block fields as zero values. Use raw HCL
	// presence so an omitted list stays absent while an empty list clears it.
	config := map[string]interface{}{"event_overrides": []interface{}{map[string]interface{}{
		"name": "clear", "events": []interface{}{"Order Placed"},
		"path_params": []interface{}{}, "query_params": []interface{}{},
		"request_body_template": "", "max_batch_size": "",
	}, map[string]interface{}{"name": "kept", "events": []interface{}{"User Created"}, "request_body_template": "{}"}}}
	rawGroup := cty.ObjectVal(map[string]cty.Value{
		"name": cty.StringVal("clear"), "events": cty.ListVal([]cty.Value{cty.StringVal("Order Placed")}),
		"path_params": cty.ListValEmpty(cty.String), "query_params": cty.NullVal(cty.List(cty.String)),
		"request_body_template": cty.NullVal(cty.String), "max_batch_size": cty.NullVal(cty.String),
	})
	raw := cty.ObjectVal(map[string]cty.Value{"config": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{"event_overrides": cty.ListVal([]cty.Value{rawGroup})})})})
	clean := destinations.HTTPV2OverrideConfig(config, raw)
	group := clean["event_overrides"].([]interface{})[0].(map[string]interface{})
	assert.Contains(t, group, "path_params")
	assert.NotContains(t, group, "query_params")
	assert.NotContains(t, group, "request_body_template")

	// With ignore_changes a planned value can come from state while the raw field is
	// null. Only SDK zero values are dropped, so the stored params are kept.
	fromState := []interface{}{map[string]interface{}{"to": "source", "from": "web"}}
	first := config["event_overrides"].([]interface{})[0].(map[string]interface{})
	first["query_params"] = fromState
	group = destinations.HTTPV2OverrideConfig(config, raw)["event_overrides"].([]interface{})[0].(map[string]interface{})
	assert.Equal(t, fromState, group["query_params"])

	// Groups with no raw counterpart (ignore_changes) pass through as planned,
	// except "" strings, which the API rejects.
	kept := config["event_overrides"].([]interface{})[1]
	assert.Equal(t, kept, clean["event_overrides"].([]interface{})[1])
	raw = cty.ObjectVal(map[string]cty.Value{"config": cty.ListVal([]cty.Value{cty.ObjectVal(map[string]cty.Value{"event_overrides": cty.NullVal(cty.List(rawGroup.Type()))})})})
	assert.Equal(t, kept, destinations.HTTPV2OverrideConfig(config, raw)["event_overrides"].([]interface{})[1])
	group = destinations.HTTPV2OverrideConfig(config, raw)["event_overrides"].([]interface{})[0].(map[string]interface{})
	assert.NotContains(t, group, "request_body_template")
	assert.NotContains(t, group, "max_batch_size")
	assert.Equal(t, []interface{}{}, group["path_params"])
}

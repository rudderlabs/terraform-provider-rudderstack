package destinations_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"

	cmt "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/cm"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack"
	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

var customerioAudienceV2TestConfigs = []c.TestConfig{
	{
		TerraformCreate: `
				rudder_account_id = "account-id-1"
			`,
		APICreate: `{
				"rudderAccountId": "account-id-1"
			}`,
		TerraformUpdate: `
				rudder_account_id = "account-id-2"
				connection_mode {
					warehouse = "cloud"
				}
			`,
		APIUpdate: `{
				"rudderAccountId": "account-id-2",
				"connectionMode": {
					"warehouse": "cloud"
				}
			}`,
	},
}

func TestDestinationResourceCustomerioAudienceV2(t *testing.T) {
	cmt.AssertDestination(t, "customerio_audience_v2", customerioAudienceV2TestConfigs)
}

// There is no acceptance test: the resource needs an existing Customer.io account,
// and AccAssertDestination would send a made-up account id to a live server.

func TestCustomerioAudienceV2ConfigValidation(t *testing.T) {
	r := rudderstack.New().ResourcesMap["rudderstack_destination_customerio_audience_v2"]
	if !assert.NotNil(t, r) {
		return
	}

	tests := map[string]struct {
		config  map[string]interface{}
		wantErr bool
	}{
		"account alone":       {map[string]interface{}{"rudder_account_id": "x"}, false},
		"account with mode":   {map[string]interface{}{"rudder_account_id": "x", "connection_mode": []interface{}{map[string]interface{}{"warehouse": "cloud"}}}, false},
		"missing account":     {map[string]interface{}{}, true},
		"too long account":    {map[string]interface{}{"rudder_account_id": string(make([]byte, 101))}, true},
		"empty account":       {map[string]interface{}{"rudder_account_id": ""}, true},
		"region":              {map[string]interface{}{"rudder_account_id": "x", "region": "US"}, true},
		"inline site_id":      {map[string]interface{}{"rudder_account_id": "x", "site_id": "s"}, true},
		"inline keys, no acc": {map[string]interface{}{"site_id": "s", "api_key": "a", "app_api_key": "b"}, true},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			raw := map[string]interface{}{"name": "n", "config": []interface{}{tt.config}}
			diags := r.Validate(terraform.NewResourceConfigRaw(raw))
			assert.Equal(t, tt.wantErr, diags.HasError(), "%v", diags)
		})
	}
}

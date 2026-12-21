package destinations_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"

	acc "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/acc"
	cmt "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/cm"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack"
	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

var customerioAudienceV2TestConfigs = []c.TestConfig{
	{
		TerraformCreate: `
				rudder_account_id = "__ACCOUNT_ID__"
			`,
		APICreate: `{
				"rudderAccountId": "__ACCOUNT_ID__"
			}`,
		TerraformUpdate: `
				rudder_account_id = "__ACCOUNT_ID__"
				connection_mode {
					warehouse = "cloud"
				}
				consent_management {
					warehouse = [{
						provider = "custom"
						resolution_strategy = "and"
						consents = ["one_warehouse", "two_warehouse", "three_warehouse"]
					}]
				}
			`,
		APIUpdate: `{
				"rudderAccountId": "__ACCOUNT_ID__",
				"connectionMode": {
					"warehouse": "cloud"
				},
				"consentManagement": {
					"warehouse": [
						{
							"provider": "custom",
							"resolutionStrategy": "and",
							"consents": [
								{"consent": "one_warehouse"},
								{"consent": "two_warehouse"},
								{"consent": "three_warehouse"}
							]
						}
					]
				}
			}`,
	},
}

func TestDestinationResourceCustomerioAudienceV2(t *testing.T) {
	cmt.AssertDestination(t, "customerio_audience_v2", customerioAudienceV2TestConfigs)
}

// The acceptance run swaps __ACCOUNT_ID__ for the oldest "customerio_audience" destination account in
// the test workspace, so no made-up id reaches the server. The account holds the credentials, which
// this repo cannot create (it only has a BigQuery account resource). CI seeds it with rudder-cli from
// .github/e2e/customerio-audience-account before this test runs. It fails when no such account
// exists; plan-only runs keep the placeholder and call no API. Create and update share one account id
// because the workspace holds a single seeded account.
func TestAccDestinationCustomerioAudienceV2(t *testing.T) {
	acc.AccAssertOAuthDestinationWithAccountType(t, "customerio_audience_v2", "customerio_audience", customerioAudienceV2TestConfigs)
}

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

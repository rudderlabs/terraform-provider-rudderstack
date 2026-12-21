package destinations_test

import (
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	acc "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/acc"
	cmt "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/cm"
	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

var zendeskV2TestConfigs = []c.TestConfig{{
	TerraformCreate: `rudder_account_id = "__ACCOUNT_ID__"`,
	APICreate:       `{"rudderAccountId":"__ACCOUNT_ID__"}`,
	TerraformUpdate: `
		rudder_account_id = "__ACCOUNT_ID__"
		source_name = "Rudder"
		create_users_as_verified = true
		send_group_calls_without_user_id = true
		remove_users_from_organization = true
		search_by_external_id = true
		connection_mode {
			android = "cloud"
			android_kotlin = "cloud"
			ios = "cloud"
			ios_swift = "cloud"
			web = "cloud"
			unity = "cloud"
			amp = "cloud"
			cloud = "cloud"
			warehouse = "cloud"
			reactnative = "cloud"
			flutter = "cloud"
			cordova = "cloud"
			shopify = "cloud"
		}
		consent_management {
			web = [{provider = "custom", consents = ["marketing"], resolution_strategy = "and"}]
		}
	`,
	APIUpdate: `{
		"rudderAccountId":"__ACCOUNT_ID__",
		"sourceName":"Rudder",
		"createUsersAsVerified":true,
		"sendGroupCallsWithoutUserId":true,
		"removeUsersFromOrganization":true,
		"searchByExternalId":true,
		"connectionMode":{
			"android":"cloud","androidKotlin":"cloud","ios":"cloud","iosSwift":"cloud",
			"web":"cloud","unity":"cloud","amp":"cloud","cloud":"cloud",
			"warehouse":"cloud","reactnative":"cloud","flutter":"cloud","cordova":"cloud","shopify":"cloud"
		},
		"consentManagement":{"web":[{"provider":"custom","consents":[{"consent":"marketing"}],"resolutionStrategy":"and"}]}
	}`,
}}

func TestDestinationResourceZendeskV2(t *testing.T) {
	cmt.AssertDestination(t, "zendesk_v2", zendeskV2TestConfigs)
}

func TestDestinationResourceZendeskV2Schema(t *testing.T) {
	meta := c.Destinations.Entries()["zendesk_v2"]
	if meta.APIType != "ZENDESK" || meta.Version != 2 {
		t.Fatalf("unexpected Zendesk v2 definition: %s %d", meta.APIType, meta.Version)
	}
	v1 := c.Destinations.Entries()["zendesk"]
	if v1.APIType != "ZENDESK" || v1.Version != 1 {
		t.Fatalf("Zendesk v1 definition changed: %s %d", v1.APIType, v1.Version)
	}
	for _, key := range []string{"email", "api_token", "domain"} {
		if _, ok := meta.ConfigSchema[key]; ok {
			t.Errorf("v2 must not expose %s", key)
		}
	}
	account := meta.ConfigSchema["rudder_account_id"]
	if account == nil || !account.Required || account.Sensitive {
		t.Fatal("rudder_account_id should be required and non-sensitive")
	}
	for _, value := range []string{"", strings.Repeat("x", 101)} {
		if !account.ValidateDiagFunc(value, cty.Path{}).HasError() {
			t.Errorf("accepted invalid account ID %q", value)
		}
	}
	if account.ValidateDiagFunc("account-id", cty.Path{}).HasError() {
		t.Fatal("valid account ID rejected")
	}
	name := meta.ConfigSchema["source_name"]
	if !name.Optional || name.ValidateDiagFunc("{{ event.name || Rudder }}", cty.Path{}).HasError() || name.ValidateDiagFunc(strings.Repeat("x", 100), cty.Path{}).HasError() {
		t.Fatal("source_name should accept optional 100-character names or dynamic templates")
	}
	for _, value := range []string{strings.Repeat("x", 101), "env.SOURCE_NAME"} {
		if !name.ValidateDiagFunc(value, cty.Path{}).HasError() {
			t.Errorf("accepted invalid source_name %q", value)
		}
	}
	modes := meta.ConfigSchema["connection_mode"].Elem.(*schema.Resource).Schema
	for _, key := range []string{"android", "android_kotlin", "ios", "ios_swift", "web", "unity", "amp", "cloud", "warehouse", "reactnative", "flutter", "cordova", "shopify"} {
		field := modes[key]
		if field == nil || !field.Optional || field.ValidateDiagFunc("device", cty.Path{}).HasError() == false || field.ValidateDiagFunc("cloud", cty.Path{}).HasError() {
			t.Errorf("invalid cloud-only connection mode for %s", key)
		}
	}
	if meta.ConfigSchema["consent_management"] == nil {
		t.Fatal("expected common consent management schema")
	}
}

func TestAccDestinationZendeskV2(t *testing.T) {
	acc.AccAssertOAuthDestinationWithAccountType(t, "zendesk_v2", "zendesk", zendeskV2TestConfigs)
}

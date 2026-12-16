package destinations_test

import (
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil"
	cmt "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/cm"
	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

func TestDestinationScriptIntegrityMapping(t *testing.T) {
	cases := []struct {
		destination string
		state       string
		api         string
	}{
		{"google_analytics4", `{"sdk_base_url_integrity":"sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}`, `{"sdkBaseUrlIntegrity":"sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}`},
		{"google_ads", `{"sdk_base_url":"https://example.ngrok.io/gtag.js","sdk_base_url_integrity":"sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}`, `{"sdkBaseUrl":"https://example.ngrok.io/gtag.js","sdkBaseUrlIntegrity":"sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}`},
		{"adobe_analytics", `{"proxy_normal_url_integrity":"sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","proxy_heartbeat_url_integrity":"sha384-BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"}`, `{"proxyNormalUrlIntegrity":"sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","proxyHeartbeatUrlIntegrity":"sha384-BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"}`},
		{"google_tag_manager", `{"server_url_integrity":[{"web":"sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}]}`, `{"serverUrlIntegrity":{"web":"sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}}`},
		{"posthog", `{"endpoint_integrity":[{"web":"sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}]}`, `{"yourInstanceIntegrity":{"web":"sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}}`},
	}

	for _, tc := range cases {
		t.Run(tc.destination, func(t *testing.T) {
			cm := c.Destinations.Entries()[tc.destination]
			api, err := cm.StateToAPI(tc.state)
			if err != nil || !testutil.JSONEq(api, tc.api) {
				t.Fatalf("StateToAPI = %s, %v; want %s", api, err, tc.api)
			}
			state, err := cm.APIToState(tc.api)
			if err != nil || !testutil.JSONEq(state, tc.state) {
				t.Fatalf("APIToState = %s, %v; want %s", state, err, tc.state)
			}
			api, err = cm.StateToAPI(`{}`)
			if err != nil || !testutil.JSONEq(api, `{}`) {
				t.Fatalf("unset StateToAPI = %s, %v; want {}", api, err)
			}
			state, err = cm.APIToState(`{}`)
			if err != nil || !testutil.JSONEq(state, `{}`) {
				t.Fatalf("unset APIToState = %s, %v; want {}", state, err)
			}
		})
	}
}

// These mock API responses echo the empty web string; the post-apply plan in
// AssertDestination must stay empty after both an omitted and an explicit web.
func TestDestinationEmptyScriptIntegrityBlocks(t *testing.T) {
	cases := []struct {
		destination string
		create      string
		update      string
		api         string
	}{
		{
			destination: "google_tag_manager",
			create:      "container_id = \"GTM-000000\"\nserver_url_integrity {}",
			update:      "container_id = \"GTM-000000\"\nserver_url_integrity { web = \"\" }",
			api:         `{"containerID":"GTM-000000","serverUrlIntegrity":{"web":""}}`,
		},
		{
			destination: "posthog",
			create:      "endpoint = \"https://app.posthog.com\"\napi_key = \"api_key\"\nconnection_mode { web = \"device\" }\nendpoint_integrity {}",
			update:      "endpoint = \"https://app.posthog.com\"\napi_key = \"api_key\"\nconnection_mode { web = \"device\" }\nendpoint_integrity { web = \"\" }",
			api:         `{"yourInstance":"https://app.posthog.com","teamApiKey":"api_key","useV2Group":true,"connectionMode":{"web":"device"},"yourInstanceIntegrity":{"web":""}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.destination, func(t *testing.T) {
			cm := c.Destinations.Entries()[tc.destination]
			field := "server_url_integrity"
			configField := "serverUrlIntegrity"
			if tc.destination == "posthog" {
				field = "endpoint_integrity"
				configField = "yourInstanceIntegrity"
			}
			for _, state := range []string{
				`{"` + field + `":[{"web":""}]}`,
				`{"` + field + `":[{}]}`,
			} {
				api, err := cm.StateToAPI(state)
				if err != nil || !testutil.JSONEq(api, `{"`+configField+`":{"web":""}}`) {
					t.Fatalf("empty block StateToAPI = %s, %v", api, err)
				}
			}
			state, err := cm.APIToState(`{"` + configField + `":{"web":""}}`)
			if err != nil || !testutil.JSONEq(state, `{"`+field+`":[{"web":""}]}`) {
				t.Fatalf("empty block APIToState = %s, %v", state, err)
			}
			cmt.AssertDestination(t, tc.destination, []c.TestConfig{{
				TerraformCreate: tc.create,
				APICreate:       tc.api,
				TerraformUpdate: tc.update,
				APIUpdate:       tc.api,
			}})
		})
	}
}

func TestDestinationScriptIntegrityValidation(t *testing.T) {
	fields := []struct {
		destination string
		field       string
		nested      bool
	}{
		{"google_analytics4", "sdk_base_url_integrity", false},
		{"google_ads", "sdk_base_url_integrity", false},
		{"adobe_analytics", "proxy_normal_url_integrity", false},
		{"adobe_analytics", "proxy_heartbeat_url_integrity", false},
		{"google_tag_manager", "server_url_integrity", true},
		{"posthog", "endpoint_integrity", true},
	}
	hash := "sha384-" + strings.Repeat("A", 64)
	valid := []string{""}
	for n := 1; n <= 5; n++ {
		valid = append(valid, strings.TrimSpace(strings.Repeat(hash+" ", n)))
	}
	invalid := []string{
		"sha256-" + strings.Repeat("A", 64),
		"sha384-" + strings.Repeat("A", 63),
		"sha384-" + strings.Repeat("A", 65),
		"sha384-" + strings.Repeat("A", 63) + "=",
		" " + hash, hash + " ", hash + "  " + hash,
		strings.Join([]string{hash, hash, hash, hash, hash, hash}, " "),
	}
	for _, field := range fields {
		t.Run(field.destination+"/"+field.field, func(t *testing.T) {
			s := c.Destinations.Entries()[field.destination].ConfigSchema[field.field]
			if !s.Optional || s.Default != nil {
				t.Fatalf("integrity field must be optional with no default: %#v", s)
			}
			if field.nested {
				if s.Type != schema.TypeList || s.MaxItems != 1 {
					t.Fatalf("expected single-item block: %#v", s)
				}
				s = s.Elem.(*schema.Resource).Schema["web"]
			}
			if s.Type != schema.TypeString || !s.Optional || s.Default != nil || s.ValidateDiagFunc == nil {
				t.Fatalf("expected optional validated web/string: %#v", s)
			}
			for _, v := range valid {
				if d := s.ValidateDiagFunc(v, cty.Path{}); d.HasError() {
					t.Errorf("valid integrity %q rejected: %v", v, d)
				}
			}
			for _, v := range invalid {
				if d := s.ValidateDiagFunc(v, cty.Path{}); !d.HasError() {
					t.Errorf("invalid integrity %q accepted", v)
				}
			}
		})
	}
}

func TestDestinationGoogleAdsSDKBaseURLValidation(t *testing.T) {
	s := c.Destinations.Entries()["google_ads"].ConfigSchema["sdk_base_url"]
	if !s.Optional || s.Default != nil || s.ValidateDiagFunc == nil {
		t.Fatalf("sdk_base_url must be optional, validated and have no default: %#v", s)
	}
	prefix := "https://example.ngrok.io/"
	// The env. alternative permits Unicode. JavaScript's 500-character limit
	// counts supplementary runes as two UTF-16 code units, unlike Go's regexp.
	valid := []string{"", "https://example.ngrok.io/gtag.js", "example.com", "{{custom || https://example.com}}", "env.CUSTOM_URL", prefix + strings.Repeat("a", 500-len(prefix)), "env." + strings.Repeat("😀", 248)}
	invalid := []string{"not_a_url", "https://localhost/gtag.js", "https://example.com/path with spaces", "https://example.com/" + strings.Repeat("a", 501-len("https://example.com/")), "env." + strings.Repeat("😀", 249)}
	for _, v := range valid {
		if d := s.ValidateDiagFunc(v, cty.Path{}); d.HasError() {
			t.Errorf("valid SDK URL %q rejected: %v", v, d)
		}
	}
	for _, v := range invalid {
		if d := s.ValidateDiagFunc(v, cty.Path{}); !d.HasError() {
			t.Errorf("invalid SDK URL %q accepted", v)
		}
	}
}

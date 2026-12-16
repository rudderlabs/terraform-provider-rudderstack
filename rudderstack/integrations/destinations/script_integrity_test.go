package destinations_test

import (
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil"
	acc "github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil/acc"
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
			// The API merges updates: a removed integrity field must be sent as
			// empty rather than omitted, even when no hash was configured.
			cleared := map[string]string{
				"google_analytics4":  `{"sdkBaseUrlIntegrity":""}`,
				"google_ads":         `{"sdkBaseUrlIntegrity":""}`,
				"adobe_analytics":    `{"proxyNormalUrlIntegrity":"","proxyHeartbeatUrlIntegrity":""}`,
				"google_tag_manager": `{"serverUrlIntegrity":{"web":""}}`,
				"posthog":            `{"yourInstanceIntegrity":{"web":""}}`,
			}[tc.destination]
			api, err = cm.StateToAPI(`{}`)
			if err != nil || !testutil.JSONEq(api, cleared) {
				t.Fatalf("removed StateToAPI = %s, %v; want %s", api, err, cleared)
			}
			for _, response := range []string{`{}`, cleared} {
				state, err = cm.APIToState(response)
				if err != nil || !testutil.JSONEq(state, `{}`) {
					t.Fatalf("cleared APIToState(%s) = %s, %v; want {}", response, state, err)
				}
			}
		})
	}
}

func TestDestinationScriptIntegrityEmptyBlockMapping(t *testing.T) {
	for _, tc := range []struct {
		destination string
		field       string
	}{
		{"google_tag_manager", "server_url_integrity"},
		{"posthog", "endpoint_integrity"},
	} {
		t.Run(tc.destination, func(t *testing.T) {
			cm := c.Destinations.Entries()[tc.destination]
			for _, state := range []string{
				`{}`,
				`{"` + tc.field + `":[]}`,
				`{"` + tc.field + `":[{}]}`,
				`{"` + tc.field + `":[{"web":""}]}`,
			} {
				api, err := cm.StateToAPI(state)
				want := map[string]string{
					"google_tag_manager": `{"serverUrlIntegrity":{"web":""}}`,
					"posthog":            `{"yourInstanceIntegrity":{"web":""}}`,
				}[tc.destination]
				if err != nil || !testutil.JSONEq(api, want) {
					t.Errorf("StateToAPI(%s) = %s, %v; want %s", state, api, err, want)
				}
			}
		})
	}
}

func TestAccDestinationScriptIntegrityRemoval(t *testing.T) {
	const hash = "sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	for _, tc := range []struct {
		destination string
		base        string
		withHash    string
		cleared     string
	}{
		{"google_analytics4", "api_secret = \"...\"\nclient_type = \"gtag\"\nmeasurement_id = \"G-000000\"", `sdk_base_url_integrity = "` + hash + `"`, `{"sdkBaseUrlIntegrity":""}`},
		{"google_ads", `conversion_id = "AW-00000000"`, `sdk_base_url_integrity = "` + hash + `"`, `{"sdkBaseUrlIntegrity":""}`},
		{"adobe_analytics", `report_suite_ids = "id001, id002"`, `proxy_normal_url_integrity = "` + hash + "\"\n" + `proxy_heartbeat_url_integrity = "` + hash + `"`, `{"proxyNormalUrlIntegrity":"","proxyHeartbeatUrlIntegrity":""}`},
		{"google_tag_manager", `container_id = "GTM-000000"`, `server_url_integrity { web = "` + hash + `" }`, `{"serverUrlIntegrity":{"web":""}}`},
		{"posthog", "endpoint = \"https://app.posthog.com\"\napi_key = \"api_key\"\nconnection_mode { web = \"device\" }", `endpoint_integrity { web = "` + hash + `" }`, `{"yourInstanceIntegrity":{"web":""}}`},
	} {
		t.Run(tc.destination, func(t *testing.T) {
			// Every run sets a hash, removes it, verifies the stored empty
			// value, and checks that the next plan is empty.
			acc.AccAssertDestinationIntegrityRemoval(t, tc.destination, tc.base+"\n"+tc.withHash, tc.base, tc.cleared)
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

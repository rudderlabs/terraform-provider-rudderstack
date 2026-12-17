package destinations_test

import (
	"strings"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/rudderlabs/terraform-provider-rudderstack/internal/testutil"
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
				"google_ads":         `{"sdkBaseUrl":"","sdkBaseUrlIntegrity":""}`,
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
	var hashes []string
	valid := []string{""}
	for _, letter := range []string{"A", "B", "C", "D", "E", "F"} {
		hashes = append(hashes, "sha384-"+strings.Repeat(letter, 64))
		if len(hashes) <= 5 {
			valid = append(valid, strings.Join(hashes, " "))
		}
	}
	invalid := []struct {
		name, value, message string
	}{
		{"text", "not-a-hash", "Invalid hash `not-a-hash`. Enter a sha384 hash (sha384-<hash>)."},
		{"sha256", "sha256-" + strings.Repeat("A", 64), "Invalid hash `sha256-" + strings.Repeat("A", 64) + "`. Enter a sha384 hash (sha384-<hash>)."},
		{"short", "sha384-" + strings.Repeat("A", 63), "Invalid hash `sha384-" + strings.Repeat("A", 63) + "`. Enter a sha384 hash (sha384-<hash>)."},
		{"long", "sha384-" + strings.Repeat("A", 65), "Invalid hash `sha384-" + strings.Repeat("A", 65) + "`. Enter a sha384 hash (sha384-<hash>)."},
		{"padding", "sha384-" + strings.Repeat("A", 63) + "=", "Invalid hash `sha384-" + strings.Repeat("A", 63) + "=`. Enter a sha384 hash (sha384-<hash>)."},
		{"base64url dash", "sha384-" + strings.Repeat("A", 32) + "-" + strings.Repeat("A", 31), "Invalid hash `sha384-" + strings.Repeat("A", 32) + "-" + strings.Repeat("A", 31) + "`. Enter a sha384 hash (sha384-<hash>)."},
		{"base64url underscore", "sha384-" + strings.Repeat("A", 32) + "_" + strings.Repeat("A", 31), "Invalid hash `sha384-" + strings.Repeat("A", 32) + "_" + strings.Repeat("A", 31) + "`. Enter a sha384 hash (sha384-<hash>)."},
		{"leading space", " " + hash, "Enter up to 5 sha384 hashes (sha384-<hash>), separated by single spaces."},
		{"trailing space", hash + " ", "Enter up to 5 sha384 hashes (sha384-<hash>), separated by single spaces."},
		{"double space", hash + "  " + hashes[1], "Enter up to 5 sha384 hashes (sha384-<hash>), separated by single spaces."},
		{"comma", hash + "," + hashes[1], "Enter up to 5 sha384 hashes (sha384-<hash>), separated by single spaces."},
		{"tab", hash + "\t" + hashes[1], "Enter up to 5 sha384 hashes (sha384-<hash>), separated by single spaces."},
		{"six hashes", strings.Join(hashes, " "), "Enter up to 5 sha384 hashes (sha384-<hash>), separated by single spaces."},
		{"duplicate", hash + " " + hash, "Duplicate hash `" + hash + "`. Enter each hash once."},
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
			path := cty.GetAttrPath(field.field)
			name := field.field
			if field.nested {
				path = path.IndexInt(0).GetAttr("web")
				name += ".web"
			}
			for _, v := range valid {
				if d := s.ValidateDiagFunc(v, path); len(d) != 0 {
					t.Errorf("valid integrity %q rejected: %v", v, d)
				}
			}
			for _, tc := range invalid {
				t.Run(tc.name, func(t *testing.T) {
					d := s.ValidateDiagFunc(tc.value, path)
					if len(d) != 1 || !d.HasError() || d[0].Summary != name+": "+tc.message || !d[0].AttributePath.Equals(path) {
						t.Errorf("validation of %q = %v; want %s: %s at %v", tc.value, d, name, tc.message, path)
					}
				})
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
	// The env. alternative permits Unicode. The API counts code points, so
	// supplementary characters each count as one toward the 500-character limit.
	valid := []string{"", "https://example.ngrok.io/gtag.js", "example.com", "{{custom || https://example.com}}", "env.CUSTOM_URL", prefix + strings.Repeat("a", 500-len(prefix)), "env." + strings.Repeat("😀", 496)}
	invalid := []struct{ value, message string }{
		{"not_a_url", "sdk_base_url: Please input a valid URL."},
		{"https://localhost/gtag.js", "sdk_base_url: Please input a valid URL."},
		{"https://example.com/path with spaces", "sdk_base_url: Please input a valid URL."},
		{"https://example.com/" + strings.Repeat("a", 501-len("https://example.com/")), "Google Ads SDK base URL must be at most 500 Unicode code points"},
		{"env." + strings.Repeat("😀", 497), "Google Ads SDK base URL must be at most 500 Unicode code points"},
	}
	path := cty.GetAttrPath("sdk_base_url")
	for _, v := range valid {
		if d := s.ValidateDiagFunc(v, path); len(d) != 0 {
			t.Errorf("valid SDK URL %q rejected: %v", v, d)
		}
	}
	for _, tc := range invalid {
		if d := s.ValidateDiagFunc(tc.value, path); len(d) != 1 || !d.HasError() || d[0].Summary != tc.message || !d[0].AttributePath.Equals(path) {
			t.Errorf("validation of %q = %v; want %s at %v", tc.value, d, tc.message, path)
		}
	}
}

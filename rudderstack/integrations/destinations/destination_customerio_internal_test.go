package destinations

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateCustomerIOConfigDiff(t *testing.T) {
	cases := []struct {
		name     string
		modes    map[string]interface{}
		sdk      string
		writeKey string
		siteID   string
		apiKey   string
		unknown  []string
		wantErr  string
	}{
		{name: "web device v2 only", modes: map[string]interface{}{"web": "device", "android": ""}, sdk: "v2", writeKey: "write"},
		{name: "web device v2 missing write key", modes: map[string]interface{}{"web": "device"}, sdk: "v2", wantErr: "write_key.web"},
		{name: "web device v1 requires site ID", modes: map[string]interface{}{"web": "device"}, sdk: "v1", wantErr: "site_id"},
		{name: "web device absent sdk requires site ID", modes: map[string]interface{}{"web": "device"}, wantErr: "site_id"},
		{name: "web device v1 with site ID", modes: map[string]interface{}{"web": "device"}, siteID: "site"},
		{name: "web device v2 mixed requires site ID", modes: map[string]interface{}{"web": "device", "cloud": "cloud"}, sdk: "v2", writeKey: "write", wantErr: "site_id"},
		{name: "web device v2 mixed requires API key", modes: map[string]interface{}{"web": "device", "cloud": "cloud"}, sdk: "v2", writeKey: "write", siteID: "site", wantErr: "api_key"},
		{name: "web device v2 mixed requires write key", modes: map[string]interface{}{"web": "device", "cloud": "cloud"}, sdk: "v2", siteID: "site", apiKey: "api", wantErr: "write_key.web"},
		{name: "web device v2 mixed with credentials", modes: map[string]interface{}{"web": "device", "cloud": "cloud"}, sdk: "v2", writeKey: "write", siteID: "site", apiKey: "api"},
		{name: "web cloud requires site ID", modes: map[string]interface{}{"web": "cloud"}, wantErr: "site_id"},
		{name: "web cloud requires API key", modes: map[string]interface{}{"web": "cloud"}, siteID: "site", wantErr: "api_key"},
		{name: "no connection mode with credentials", siteID: "site", apiKey: "api"},
		{name: "unknown site ID with known requirement", modes: map[string]interface{}{"web": "cloud"}, apiKey: "api", unknown: []string{"config.0.site_id"}},
		{name: "unknown API key with known requirement", modes: map[string]interface{}{"web": "cloud"}, siteID: "site", unknown: []string{"config.0.api_key"}},
		{name: "unknown write key in v2", modes: map[string]interface{}{"web": "device"}, sdk: "v2", unknown: []string{"config.0.write_key.0.web"}},
		{name: "unknown SDK may allow missing site ID", modes: map[string]interface{}{"web": "device"}, writeKey: "write", unknown: []string{"config.0.sdk_version.0.web"}},
		{name: "unknown web mode may allow missing credentials", modes: map[string]interface{}{"web": ""}, sdk: "v2", unknown: []string{"config.0.connection_mode.0.web"}},
		{name: "unknown other mode may allow missing credentials", modes: map[string]interface{}{"web": "device", "cloud": ""}, sdk: "v2", writeKey: "write", unknown: []string{"config.0.connection_mode.0.cloud"}},
		{name: "known other mode requires site ID despite unknown web", modes: map[string]interface{}{"web": "", "cloud": "cloud"}, sdk: "v2", unknown: []string{"config.0.connection_mode.0.web"}, wantErr: "site_id"},
		{name: "known web cloud requires site ID despite unknown SDK", modes: map[string]interface{}{"web": "cloud"}, unknown: []string{"config.0.sdk_version.0.web"}, wantErr: "site_id"},
		{name: "known v1 requires site ID despite unknown other mode", modes: map[string]interface{}{"web": "device", "cloud": ""}, sdk: "v1", unknown: []string{"config.0.connection_mode.0.cloud"}, wantErr: "site_id"},
		{name: "known web v2 requires write key despite unknown other mode", modes: map[string]interface{}{"web": "device", "cloud": ""}, sdk: "v2", unknown: []string{"config.0.connection_mode.0.cloud"}, wantErr: "write_key.web"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			config := map[string]interface{}{
				"site_id": tc.siteID, "api_key": tc.apiKey,
			}
			if tc.modes != nil {
				config["connection_mode"] = []interface{}{tc.modes}
			}
			if tc.sdk != "" {
				config["sdk_version"] = []interface{}{map[string]interface{}{"web": tc.sdk}}
			}
			if tc.writeKey != "" {
				config["write_key"] = []interface{}{map[string]interface{}{"web": tc.writeKey}}
			}
			valueKnown := func(path string) bool {
				for _, unknown := range tc.unknown {
					if path == unknown || (len(path) < len(unknown) && unknown[:len(path)] == path && unknown[len(path)] == '.') {
						return false
					}
				}
				return true
			}
			err := validateCustomerIOConfigDiff(config, valueKnown)
			if tc.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.wantErr)
			}
		})
	}
}

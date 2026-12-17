package destinations_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"

	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

// Exercise the SDK diff, including the list count: leaf-only suppression
// cannot remove the recurring diff for an empty optional block.
func TestDestinationScriptIntegrityEmptyBlockDiff(t *testing.T) {
	const hash = "sha384-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	for _, tc := range []struct {
		destination string
		field       string
	}{
		{"google_tag_manager", "server_url_integrity"},
		{"posthog", "endpoint_integrity"},
	} {
		t.Run(tc.destination, func(t *testing.T) {
			r := &schema.Resource{Schema: map[string]*schema.Schema{"integrity": c.Destinations.Entries()[tc.destination].ConfigSchema[tc.field]}}
			for _, test := range []struct {
				name   string
				stored []interface{}
				config []interface{}
				change bool
			}{
				{"absent_to_empty_block", nil, []interface{}{map[string]interface{}{}}, false},
				{"absent_to_empty_web", nil, []interface{}{map[string]interface{}{"web": ""}}, false},
				{"absent_to_hash", nil, []interface{}{map[string]interface{}{"web": hash}}, true},
				{"hash_to_absent", []interface{}{map[string]interface{}{"web": hash}}, nil, true},
				{"hash_to_empty_block", []interface{}{map[string]interface{}{"web": hash}}, []interface{}{map[string]interface{}{}}, true},
				{"hash_to_empty_web", []interface{}{map[string]interface{}{"web": hash}}, []interface{}{map[string]interface{}{"web": ""}}, true},
				{"hash_to_same_hash", []interface{}{map[string]interface{}{"web": hash}}, []interface{}{map[string]interface{}{"web": hash}}, false},
				{"hash_to_other_hash", []interface{}{map[string]interface{}{"web": hash}}, []interface{}{map[string]interface{}{"web": "sha384-BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"}}, true},
			} {
				t.Run(test.name, func(t *testing.T) {
					stateData := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{"integrity": test.stored})
					stateData.SetId("existing")
					diff, err := r.Diff(context.Background(), stateData.State(), terraform.NewResourceConfigRaw(map[string]interface{}{"integrity": test.config}), nil)
					if err != nil {
						t.Fatal(err)
					}
					if got := !diff.Empty(); got != test.change {
						t.Errorf("change = %v, want %v: %#v", got, test.change, diff.Attributes)
					}
				})
			}
		})
	}
}

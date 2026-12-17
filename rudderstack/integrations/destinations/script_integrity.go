package destinations

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

// clearableStringProperty sends an empty string to clear a previously stored value.
// API updates merge config, so omitting a removed key would leave its old value.
// An empty API value is left out of Terraform state (including its web block).
func clearableStringProperty(apiKey, terraformKey string) c.ConfigProperty {
	return c.ConfigProperty{
		FromStateFunc: func(config, state string) (string, error) {
			return sjson.Set(config, apiKey, gjson.Get(state, terraformKey).String())
		},
		ToStateFunc: func(state, config string) (string, error) {
			value := gjson.Get(config, apiKey)
			if !value.Exists() || value.String() == "" {
				return state, nil
			}
			return sjson.Set(state, terraformKey, value.String())
		},
	}
}

// suppressEmptyScriptIntegrityBlock treats an explicitly empty web block as
// equivalent to an absent block. The SDK cannot suppress a TypeList's count
// difference with a leaf-level DiffSuppressFunc, so suppress it on the block
// itself only when neither old nor new has a hash.
func suppressEmptyScriptIntegrityBlock(key, oldValue, newValue string, d *schema.ResourceData) bool {
	if oldValue != "0" || newValue != "1" || !strings.HasSuffix(key, ".#") {
		return false
	}
	webKey := strings.TrimSuffix(key, ".#") + ".0.web"
	oldWeb, newWeb := d.GetChange(webKey)
	return oldWeb == "" && newWeb == ""
}

// scriptIntegrityPattern matches the dashboard's SRI format: zero to five
// space-separated SHA-384 hashes (or an empty value).
const scriptIntegrityPattern = `^$|^sha384-[A-Za-z0-9+/]{64}( sha384-[A-Za-z0-9+/]{64}){0,4}$`

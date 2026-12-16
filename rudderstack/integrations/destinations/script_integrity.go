package destinations

import (
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

// scriptIntegrityProperty sends an empty string to clear a previously stored hash.
// API updates merge config, so omitting a removed key would leave its old value.
// An empty API value is left out of Terraform state (including its web block).
func scriptIntegrityProperty(apiKey, terraformKey string) c.ConfigProperty {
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

// scriptIntegrityPattern matches the dashboard's SRI format: zero to five
// space-separated SHA-384 hashes (or an empty value).
const scriptIntegrityPattern = `^$|^sha384-[A-Za-z0-9+/]{64}( sha384-[A-Za-z0-9+/]{64}){0,4}$`

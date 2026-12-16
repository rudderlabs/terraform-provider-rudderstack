package destinations

import (
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

// scriptIntegrityPattern matches the dashboard's SRI format: zero to five
// space-separated SHA-384 hashes (or an empty value).
const scriptIntegrityPattern = `^$|^sha384-[A-Za-z0-9+/]{64}( sha384-[A-Za-z0-9+/]{64}){0,4}$`

// webScriptIntegrity preserves an explicitly empty block as {"web":""} while
// keeping an omitted block out of the API config. Terraform serializes an
// empty optional web field as either "" or an absent key in its block.
func webScriptIntegrity(apiKey, terraformKey string) c.ConfigProperty {
	property := c.Simple(apiKey+".web", terraformKey+".0.web")
	property.FromStateFunc = func(config, state string) (string, error) {
		block := gjson.Get(state, terraformKey)
		if !block.IsArray() || len(block.Array()) == 0 {
			return config, nil
		}
		web := gjson.Get(state, terraformKey+".0.web")
		if web.Exists() {
			return sjson.Set(config, apiKey+".web", web.Value())
		}
		return sjson.Set(config, apiKey+".web", "")
	}
	return property
}

package destinations

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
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

// Each SRI token must use the dashboard's SHA-384/base64 format.
var scriptIntegrityHashPattern = regexp.MustCompile(`^sha384-[A-Za-z0-9+/]{64}$`)

// validateScriptIntegrity applies the dashboard's single-space, five-distinct-hash
// rule. The SDK passes only "web" for nested leaves, so callers supply the full
// Terraform field name for actionable diagnostics while retaining the cty path.
func validateScriptIntegrity(field string) schema.SchemaValidateDiagFunc {
	return func(value interface{}, path cty.Path) diag.Diagnostics {
		hashes, ok := value.(string)
		if !ok {
			return diag.Diagnostics{{Severity: diag.Error, Summary: field + " must be a string", AttributePath: path}}
		}
		if hashes == "" {
			return nil
		}

		parts := strings.Split(hashes, " ")
		badSeparator := strings.Contains(hashes, ",") || strings.TrimSpace(hashes) != hashes
		for _, r := range hashes {
			if unicode.IsSpace(r) && r != ' ' {
				badSeparator = true
				break
			}
		}
		if badSeparator || len(parts) > 5 {
			return diag.Diagnostics{{Severity: diag.Error, Summary: field + ": Enter up to 5 sha384 hashes (sha384-<hash>), separated by single spaces.", AttributePath: path}}
		}
		for _, hash := range parts {
			if hash == "" {
				return diag.Diagnostics{{Severity: diag.Error, Summary: field + ": Enter up to 5 sha384 hashes (sha384-<hash>), separated by single spaces.", AttributePath: path}}
			}
		}

		var diagnostics diag.Diagnostics
		seen := make(map[string]bool, len(parts))
		for _, hash := range parts {
			switch {
			case !scriptIntegrityHashPattern.MatchString(hash):
				diagnostics = append(diagnostics, diag.Diagnostic{Severity: diag.Error, Summary: fmt.Sprintf("%s: Invalid hash `%s`. Enter a sha384 hash (sha384-<hash>).", field, hash), AttributePath: path})
			case seen[hash]:
				diagnostics = append(diagnostics, diag.Diagnostic{Severity: diag.Error, Summary: fmt.Sprintf("%s: Duplicate hash `%s`. Enter each hash once.", field, hash), AttributePath: path})
			default:
				seen[hash] = true
			}
		}
		return diagnostics
	}
}

package destinations

import (
	"fmt"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

// IP and local/ngrok endpoints are excluded by the v1 HTTP URL contract. RE2
// cannot express the upstream negative lookaheads, so use separate validators.
var validateHTTPURL = c.ValidateAll(
	c.StringMatchesRegexp(`^(https?://)([a-zA-Z0-9-]{1,63}\.)+[a-zA-Z]{2,}(:(6553[0-5]|655[0-2][0-9]|65[0-4][0-9]{2}|6[0-4][0-9]{3}|[1-5]\d{4}|[1-9]\d{1,3}))?(/.*)?$`),
	c.StringNotMatchesRegexp(`^https?://[^/]*\.ngrok\.io(?:[:/].*)?$`),
	c.StringNotMatchesRegexp(`^https?://(?:localhost[^/:]*|[^/]*\.localhost[^/:]*)(?:[:/].*)?$`),
)

func init() {
	sourceTypes := []string{"android", "androidKotlin", "ios", "iosSwift", "web", "unity", "amp", "cloud", "reactnative", "flutter", "cordova", "shopify"}
	commonProperties, commonSchema := GetCommonConfigMeta(sourceTypes)

	properties := []c.ConfigProperty{
		c.Simple("apiUrl", "api_url"),
		c.Simple("authenticationEnabled", "authentication_enabled"),
		c.Simple("rudderAccountId", "rudder_account_id", c.SkipZeroValue),
		c.Simple("method", "method"),
		c.Simple("format", "format"),
		c.Simple("requestBodyTemplate", "request_body_template"),
		c.Simple("supportedMessageTypes", "supported_message_types"),
		c.ArrayWithObjects("headers", "headers", map[string]interface{}{"to": "to", "from": "from"}),
		c.ArrayWithObjects("queryParams", "query_params", map[string]interface{}{"to": "to", "from": "from"}),
		c.ArrayWithObjects("pathParams", "path_params", map[string]interface{}{"path": "path"}),
		c.Simple("maxBatchSize", "max_batch_size", c.SkipZeroValue),
		httpEventOverridesProperty(),
	}

	destinationSchema := map[string]*schema.Schema{
		"api_url": {
			Type: schema.TypeString, Required: true,
			Description:      "Base URL for the HTTP endpoint (domain names only).",
			ValidateDiagFunc: validateHTTPURL,
		},
		"authentication_enabled": {
			Type: schema.TypeBool, Required: true,
			Description: "Whether to use a RudderStack account for authentication.",
		},
		"rudder_account_id": {
			Type: schema.TypeString, Optional: true,
			Description:  "Account ID to use when authentication_enabled is true. Credentials belong to the account, not this destination.",
			ValidateFunc: validation.StringLenBetween(1, 100),
		},
		"method": {
			Type: schema.TypeString, Required: true,
			Description:  "HTTP method for requests.",
			ValidateFunc: validation.StringInSlice([]string{"POST", "PUT", "PATCH", "GET", "DELETE"}, false),
		},
		"format": {
			Type: schema.TypeString, Required: true,
			Description:  "Request body format. JSON and XML require max_batch_size; FORM cannot use override batch sizes.",
			ValidateFunc: validation.StringInSlice([]string{"JSON", "XML", "FORM"}, false),
		},
		"request_body_template": {
			Type: schema.TypeString, Required: true,
			Description:      "JSONata expression used to build the outgoing request body.",
			ValidateDiagFunc: c.StringMatchesRegexp(`^[\s\S]+$`),
		},
		"supported_message_types": {
			Type: schema.TypeList, Required: true, MinItems: 1,
			Description: "Message types to deliver to this destination.",
			Elem:        &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.StringInSlice([]string{"identify", "track", "page", "screen", "group", "alias"}, false)},
		},
		"headers":      httpV2KeyValueList("Custom HTTP headers (may contain credentials); prefer the referenced account for authentication. This list is sensitive and may still be stored in Terraform state.", true),
		"query_params": httpV2KeyValueList("Ordered query parameters.", false),
		"path_params":  httpV2PathParamsList(),
		"max_batch_size": {
			Type: schema.TypeString, Optional: true,
			Description:      "Batch size (1-5000), required for JSON and XML.",
			ValidateDiagFunc: c.StringMatchesRegexp(`^([1-9][0-9]{0,2}|[1-4][0-9]{3}|5000)$`),
		},
		"event_overrides": {
			Type: schema.TypeList, Optional: true, MaxItems: 20,
			Description: "Per-event request overrides; at least one request setting must be specified for each group.",
			Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"name":                  {Type: schema.TypeString, Required: true, ValidateFunc: validation.All(validation.StringIsNotWhiteSpace, validation.StringLenBetween(1, 100))},
				"events":                {Type: schema.TypeList, Required: true, MinItems: 1, MaxItems: 100, Elem: &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.StringIsNotWhiteSpace}},
				"path_params":           httpV2PathParamsList(),
				"query_params":          httpV2KeyValueList("Override query parameters.", false),
				"request_body_template": {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp(`^[\s\S]+$`)},
				"max_batch_size":        {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp(`^([1-9][0-9]{0,2}|[1-4][0-9]{3}|5000)$`)},
			}},
		},
		"connection_mode": {
			Type: schema.TypeList, Optional: true, MaxItems: 1,
			Description: "Cloud connection mode for supported source types.",
			Elem:        &schema.Resource{Schema: map[string]*schema.Schema{}},
		},
	}
	for key, value := range commonSchema {
		destinationSchema[key] = value
	}
	connectionSchema := destinationSchema["connection_mode"].Elem.(*schema.Resource).Schema
	for _, sourceType := range sourceTypes {
		key := camelToSnake(sourceType)
		properties = append(properties, c.Simple("connectionMode."+sourceType, "connection_mode.0."+key, c.SkipZeroValue))
		connectionSchema[key] = &schema.Schema{Type: schema.TypeString, Optional: true, ValidateFunc: validation.StringInSlice([]string{"cloud"}, false)}
	}

	// These legacy source-scoped consent keys are explicit in the HTTP v2 schema,
	// unlike the common consent_management provider list.
	consentSources := []string{"android", "ios", "web", "unity", "amp", "cloud", "reactnative", "flutter", "cordova", "shopify"}
	for _, field := range []struct{ api, tf, item string }{
		{"oneTrustCookieCategories", "one_trust_cookie_categories", "oneTrustCookieCategory"},
		{"ketchConsentPurposes", "ketch_consent_purposes", "purpose"},
	} {
		fields := map[string]*schema.Schema{}
		for _, sourceType := range consentSources {
			properties = append(properties, c.ArrayWithObjects(field.api+"."+sourceType, field.tf+".0."+sourceType, map[string]interface{}{field.item: camelToSnake(field.item)}))
			fields[sourceType] = &schema.Schema{
				Type: schema.TypeList, Optional: true, ConfigMode: schema.SchemaConfigModeAttr,
				Elem: &schema.Resource{Schema: map[string]*schema.Schema{
					camelToSnake(field.item): {Type: schema.TypeString, Optional: true, ValidateFunc: validation.StringLenBetween(0, 100)},
				}},
			}
		}
		destinationSchema[field.tf] = &schema.Schema{Type: schema.TypeList, Optional: true, MaxItems: 1, Elem: &schema.Resource{Schema: fields}}
	}

	properties = append(properties, commonProperties...)
	c.Destinations.Register("http_v2", c.ConfigMeta{APIType: "HTTP", Version: 2, Properties: properties, ConfigSchema: destinationSchema})
}

func httpV2KeyValueList(description string, header bool) *schema.Schema {
	key := &schema.Schema{Type: schema.TypeString, Required: true}
	if header {
		key.ValidateDiagFunc = c.StringMatchesRegexp(`^[A-Za-z0-9!#$%&'*+.^_` + "`" + `|~-]{1,100}$`)
	} else {
		key.ValidateDiagFunc = c.StringMatchesRegexp(`^[A-Za-z0-9!#$%&'*+.^_` + "`" + `|~\- ]{1,100}$`)
	}
	return &schema.Schema{Type: schema.TypeList, Optional: true, ConfigMode: schema.SchemaConfigModeAttr, Description: description, Sensitive: header,
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"to":   key,
			"from": {Type: schema.TypeString, Optional: true},
		}},
	}
}

func httpV2PathParamsList() *schema.Schema {
	return &schema.Schema{Type: schema.TypeList, Optional: true, ConfigMode: schema.SchemaConfigModeAttr, Description: "Ordered path segments.",
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{"path": {Type: schema.TypeString, Optional: true}}},
	}
}

func httpEventOverridesProperty() c.ConfigProperty {
	fields := map[string]string{
		"name": "name", "events": "events", "pathParams": "path_params", "queryParams": "query_params",
		"requestBodyTemplate": "request_body_template", "maxBatchSize": "max_batch_size",
	}
	inverse := map[string]string{}
	for api, tf := range fields {
		inverse[tf] = api
	}
	convert := func(items []interface{}, names map[string]string, writingAPI bool) []interface{} {
		out := make([]interface{}, 0, len(items))
		for _, raw := range items {
			obj := map[string]interface{}{}
			for key, value := range raw.(map[string]interface{}) {
				name, ok := names[key]
				if !ok {
					continue
				}
				if writingAPI && key != "name" && key != "events" && key != "path_params" && key != "query_params" && c.SkipZeroValue(value) {
					continue
				}
				obj[name] = value // Nested path/query item keys are identical on both sides.
			}
			out = append(out, obj)
		}
		return out
	}
	return c.ConfigProperty{
		FromStateFunc: func(config, state string) (string, error) {
			v := gjson.Get(state, "event_overrides")
			if !v.Exists() || !v.IsArray() || len(v.Array()) == 0 {
				return config, nil
			}
			return sjson.Set(config, "eventOverrides", convert(v.Value().([]interface{}), inverse, true))
		},
		ToStateFunc: func(state, config string) (string, error) {
			v := gjson.Get(config, "eventOverrides")
			if !v.Exists() || !v.IsArray() {
				return state, nil
			}
			return sjson.Set(state, "event_overrides", convert(v.Value().([]interface{}), fields, false))
		},
	}
}

// HTTPV2OverrideConfig removes SDK-injected zero values for omitted override fields.
// In particular, an explicitly empty parameter list clears inherited parameters,
// whereas an omitted list must not be sent to the API.
func HTTPV2OverrideConfig(config map[string]interface{}, raw cty.Value) map[string]interface{} {
	if raw.IsNull() || !raw.IsKnown() || !raw.Type().IsObjectType() {
		return config
	}
	blocks := raw.GetAttr("config")
	if !blocks.IsKnown() || blocks.IsNull() || blocks.LengthInt() == 0 {
		return config
	}
	overrides := blocks.Index(cty.NumberIntVal(0)).GetAttr("event_overrides")
	if !overrides.IsKnown() || overrides.IsNull() {
		return config
	}
	groups, ok := config["event_overrides"].([]interface{})
	if !ok || len(groups) != overrides.LengthInt() {
		return config
	}
	result := make(map[string]interface{}, len(config))
	for key, value := range config {
		result[key] = value
	}
	clean := make([]interface{}, len(groups))
	for i, group := range groups {
		fields := make(map[string]interface{}, len(group.(map[string]interface{})))
		rawGroup := overrides.Index(cty.NumberIntVal(int64(i)))
		for key, value := range group.(map[string]interface{}) {
			if rawGroup.IsKnown() && !rawGroup.GetAttr(key).IsNull() {
				fields[key] = value
			}
		}
		clean[i] = fields
	}
	result["event_overrides"] = clean
	return result
}

// ValidateHTTPV2Config checks cross-field requirements that JSON Schema expresses
// with if/then/anyOf and which cannot be represented by single-field validators.
func ValidateHTTPV2Config(config map[string]interface{}, known func(string) bool) error {
	accountID, _ := config["rudder_account_id"].(string)
	if config["authentication_enabled"] == true && known("rudder_account_id") && strings.TrimSpace(accountID) == "" {
		return fmt.Errorf("rudder_account_id is required when authentication_enabled is true")
	}
	format, _ := config["format"].(string)
	if (format == "JSON" || format == "XML") && known("max_batch_size") && config["max_batch_size"] == "" {
		return fmt.Errorf("max_batch_size is required for JSON and XML")
	}
	if err := httpV2Unique(config["supported_message_types"], "supported_message_types"); err != nil {
		return err
	}
	if groups, ok := config["event_overrides"].([]interface{}); ok {
		for i, raw := range groups {
			group := raw.(map[string]interface{})
			hasOverride := false
			for _, field := range []string{"path_params", "query_params"} {
				if _, ok := group[field]; ok {
					hasOverride = true
				}
			}
			for _, field := range []string{"request_body_template", "max_batch_size"} {
				if value, ok := group[field]; ok && !c.SkipZeroValue(value) {
					hasOverride = true
				}
			}
			if !hasOverride {
				return fmt.Errorf("event_overrides[%d] must override at least one request setting", i)
			}
			if value, ok := group["max_batch_size"].(string); format == "FORM" && ok && value != "" {
				return fmt.Errorf("event_overrides[%d].max_batch_size is not supported for FORM", i)
			}
			if err := httpV2Unique(group["events"], fmt.Sprintf("event_overrides[%d].events", i)); err != nil {
				return err
			}
		}
	}
	return nil
}

func httpV2Unique(value interface{}, field string) error {
	items, ok := value.([]interface{})
	if !ok {
		return nil
	}
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		name, ok := item.(string)
		if !ok {
			continue
		}
		if seen[name] {
			return fmt.Errorf("%s contains duplicate value %q", field, name)
		}
		seen[name] = true
	}
	return nil
}

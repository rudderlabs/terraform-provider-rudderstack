package destinations

import (
	"maps"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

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
		c.ArrayWithObjects("eventOverrides", "event_overrides", map[string]interface{}{
			"name": "name", "events": "events", "pathParams": "path_params", "queryParams": "query_params",
			"requestBodyTemplate": "request_body_template", "maxBatchSize": "max_batch_size",
		}),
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
			Description:  "Account ID to use when authentication_enabled is true; may be empty when authentication is disabled. Credentials belong to the account, not this destination.",
			ValidateFunc: validation.StringLenBetween(0, 100),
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
		"headers":      httpV2KeyValueList("Custom HTTP headers; each item requires both `to` and `from`. Values are stored in plain text in Terraform state and returned by the API; put credentials on the referenced account instead.", true),
		"query_params": httpV2KeyValueList("Ordered query parameters; each item requires both `to` and `from`.", false),
		"path_params":  httpV2PathParamsList("Ordered path segments; each item requires `path`."),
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
				"path_params":           httpV2PathParamsList("Override path segments; each item requires `path`. Omit to inherit the destination's list; set `[]` to send none. Terraform plans no change when you switch between the two, so the switch is applied with your next other change to this destination."),
				"query_params":          httpV2KeyValueList("Override query parameters; each item requires both `to` and `from`. Omit to inherit the destination's list; set `[]` to send none. Terraform plans no change when you switch between the two, so the switch is applied with your next other change to this destination.", false),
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
	return &schema.Schema{Type: schema.TypeList, Optional: true, ConfigMode: schema.SchemaConfigModeAttr, Description: description,
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"to":   key,
			"from": {Type: schema.TypeString, Required: true},
		}},
	}
}

func httpV2PathParamsList(description string) *schema.Schema {
	return &schema.Schema{Type: schema.TypeList, Optional: true, ConfigMode: schema.SchemaConfigModeAttr, Description: description,
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{"path": {Type: schema.TypeString, Required: true}}},
	}
}

// HTTPV2OverrideConfig removes SDK-injected zero values for omitted override fields.
// In particular, an explicitly empty parameter list clears inherited parameters,
// whereas an omitted list must not be sent to the API.
//
// Only Create and Update call it. With ignore_changes the plan can hold override
// groups, or values from state, that the raw config lacks; those pass through as
// planned, except "" strings: the validators reject an explicit "", so "" always
// means omitted and the API rejects it.
func HTTPV2OverrideConfig(config map[string]interface{}, raw cty.Value) map[string]interface{} {
	overrides := raw.GetAttr("config").Index(cty.NumberIntVal(0)).GetAttr("event_overrides")
	var rawGroups []cty.Value
	if overrides.IsKnown() && !overrides.IsNull() {
		rawGroups = overrides.AsValueSlice()
	}
	groups := config["event_overrides"].([]interface{})
	result := maps.Clone(config)
	clean := make([]interface{}, len(groups))
	for i, group := range groups {
		g := group.(map[string]interface{})
		fields := make(map[string]interface{}, len(g))
		for key, value := range g {
			omitted := i < len(rawGroups) && rawGroups[i].GetAttr(key).IsNull() && c.SkipZeroValue(value)
			if value != "" && !omitted {
				fields[key] = value
			}
		}
		clean[i] = fields
	}
	result["event_overrides"] = clean
	return result
}

package destinations

import (
	"regexp"
	"unicode/utf8"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

func init() {
	supportedSourceTypes := []string{"web"}
	commonProperties, commonSchema := GetCommonConfigMeta(supportedSourceTypes)

	properties := []c.ConfigProperty{
		c.Simple("conversionID", "conversion_id"),
		clearableStringProperty("sdkBaseUrl", "sdk_base_url"),
		clearableStringProperty("sdkBaseUrlIntegrity", "sdk_base_url_integrity"),
		c.ArrayWithObjects("pageLoadConversions", "page_load_conversions", map[string]interface{}{
			"conversionLabel": "label",
			"name":            "name",
		}),
		c.ArrayWithObjects("clickEventConversions", "click_event_conversions", map[string]interface{}{
			"conversionLabel": "label",
			"name":            "name",
		}),
		c.Simple("defaultPageConversion", "default_page_conversion", c.SkipZeroValue),
		c.Simple("dynamicRemarketing.web", "dynamic_remarketing.0.web"),
		c.Simple("conversionLinker", "conversion_linker"),
		c.Simple("sendPageView", "send_page_view"),
		c.Simple("disableAdPersonalization", "disable_ad_personalization", c.SkipZeroValue),
		c.ArrayWithStrings("whitelistedEvents", "eventName", "event_filtering.0.whitelist"),
		c.ArrayWithStrings("blacklistedEvents", "eventName", "event_filtering.0.blacklist"),
		c.Discriminator("eventFilteringOption", c.DiscriminatorValues{
			"event_filtering.0.whitelist": "whitelistedEvents",
			"event_filtering.0.blacklist": "blacklistedEvents",
		}),
		c.Simple("useNativeSDK.web", "use_native_sdk.0.web"),
		c.Simple("connectionMode.web", "connection_mode.0.web", c.SkipZeroValue),
	}

	properties = append(properties, commonProperties...)

	schema := map[string]*schema.Schema{
		"conversion_id": {
			Type:             schema.TypeString,
			Required:         true,
			Description:      "Enter your Google Ads Conversion ID.",
			ValidateDiagFunc: c.StringMatchesRegexp("(^\\{\\{.*\\|\\|(.*)\\}\\}$)|(^env[.].+)|^AW-(.{0,100})$"),
		},
		"sdk_base_url": {
			Type:        schema.TypeString,
			Optional:    true,
			Description: "Full Google Ads SDK script URL, including the https:// scheme (up to 500 characters). The SDK appends ?id=<conversion ID> and throws if the URL has no scheme, even though the API accepts bare domains.",
			// The API's Unicode length lookahead counts code points and is not supported by Go's regexp engine.
			// Keep its URL alternatives and length bound as independent validators.
			ValidateDiagFunc: c.ValidateAll(
				validateGoogleAdsSDKBaseURLFormat,
				validateGoogleAdsSDKBaseURLLength,
			),
		},
		"sdk_base_url_integrity": {
			Type:             schema.TypeString,
			Optional:         true,
			Description:      "SHA-384 integrity hash(es) for the custom Google Ads SDK script URL, separated by single spaces (up to five). Leaving this field unset removes a hash previously set in the dashboard.",
			ValidateDiagFunc: validateScriptIntegrity("sdk_base_url_integrity"),
		},
		"page_load_conversions": {
			Type:        schema.TypeList,
			Optional:    true,
			Description: "You can configure the page load conversions for multiple instances.",
			ConfigMode:  schema.SchemaConfigModeAttr,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"label": {
						Type:             schema.TypeString,
						Required:         true,
						Description:      "Provide the conversion label from Google Ads.",
						ValidateDiagFunc: c.StringMatchesRegexp("(^\\{\\{.*\\|\\|(.*)\\}\\}$)|(^env[.].+)|^(.{0,100})$"),
					},
					"name": {
						Type:             schema.TypeString,
						Required:         true,
						Description:      "Enter the name of the `page` event to be sent to Google Ads.",
						ValidateDiagFunc: c.StringMatchesRegexp("(^\\{\\{.*\\|\\|(.*)\\}\\}$)|(^env[.].+)|^(.{0,100})$"),
					},
				},
			},
		},
		"click_event_conversions": {
			Type:        schema.TypeList,
			Optional:    true,
			Description: "For `track` calls, you can configure these fields.",
			ConfigMode:  schema.SchemaConfigModeAttr,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"label": {
						Type:             schema.TypeString,
						Required:         true,
						Description:      "Enter your Google Ads conversion label.",
						ValidateDiagFunc: c.StringMatchesRegexp("(^\\{\\{.*\\|\\|(.*)\\}\\}$)|(^env[.].+)|^(.{0,100})$"),
					},
					"name": {
						Type:             schema.TypeString,
						Required:         true,
						Description:      "Enter the name of the `track` event to be sent to Google Ads.",
						ValidateDiagFunc: c.StringMatchesRegexp("(^\\{\\{.*\\|\\|(.*)\\}\\}$)|(^env[.].+)|^(.{0,100})$"),
					},
				},
			},
		},
		"default_page_conversion": {
			Type:             schema.TypeString,
			Optional:         true,
			Description:      "Enter the default conversion label.",
			ValidateDiagFunc: c.StringMatchesRegexp("(^\\{\\{.*\\|\\|(.*)\\}\\}$)|(^env[.].+)|^(.{0,100})$"),
		},
		"dynamic_remarketing": {
			Type:        schema.TypeList,
			MaxItems:    1,
			Optional:    true,
			Description: "Enabling this tracking mode allows RudderStack to leverage Google Ads' Dynamic Remarketing feature for event tracking.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"web": {
						Type:     schema.TypeBool,
						Optional: true,
					},
				},
			},
		},
		"conversion_linker": {
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     true,
			Description: "This setting is enabled by default. If you don't want the global site tag (gtag.js) to set first-party cookies on your website domain, you should disable this setting.",
		},
		"send_page_view": {
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     true,
			Description: "Enabling this setting configures Google Ads to automatically send your `page` events.",
		},
		"disable_ad_personalization": {
			Type:        schema.TypeBool,
			Optional:    true,
			Description: "Enable this setting to programmatically disable ad personalization.",
		},
		"event_filtering": {
			Type:        schema.TypeList,
			MaxItems:    1,
			Optional:    true,
			Description: "With this option, you can determine which events are blocked or allowed to flow through to Google Ads.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"whitelist": {
						Type:         schema.TypeList,
						Optional:     true,
						Description:  "Enter the event names to be allowlisted.",
						ExactlyOneOf: []string{"config.0.event_filtering.0.whitelist", "config.0.event_filtering.0.blacklist"},
						Elem: &schema.Schema{
							Type: schema.TypeString,
						},
					},
					"blacklist": {
						Type:         schema.TypeList,
						Optional:     true,
						Description:  "Enter the event names to be denylisted.",
						ExactlyOneOf: []string{"config.0.event_filtering.0.whitelist", "config.0.event_filtering.0.blacklist"},
						Elem: &schema.Schema{
							Type: schema.TypeString,
						},
					},
				},
			},
		},
		"use_native_sdk": {
			Type:        schema.TypeList,
			MaxItems:    1,
			Optional:    true,
			Description: "As this is a device mode destination, this setting will always be enabled.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"web": {
						Type:     schema.TypeBool,
						Optional: true,
					},
				},
			},
		},
		"connection_mode": {
			Type:        schema.TypeList,
			MaxItems:    1,
			Optional:    true,
			Description: "Set the connection mode used to send events to Google Ads for each source type.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"web": {
						Type:             schema.TypeString,
						Optional:         true,
						Description:      "Connection mode for web sources. Google Ads only supports device mode.",
						ValidateDiagFunc: c.StringMatchesRegexp("^(device)$"),
					},
				},
			},
		},
	}

	for key, value := range commonSchema {
		schema[key] = value
	}

	c.Destinations.Register("google_ads", c.ConfigMeta{
		APIType:      "GOOGLEADS",
		Version:      1,
		Properties:   properties,
		ConfigSchema: schema,
	})
}

var googleAdsSDKBaseURLPattern = regexp.MustCompile(`^(?:\{\{.*\|\|(.*)\}\}|env[.].+|(?:http(s)?://)?[\w.-]+(?:\.[\w.-]+)+[\w\-._~:/?#[\]@!$&'()*+,;=.]*)?$`)

func validateGoogleAdsSDKBaseURLFormat(value interface{}, path cty.Path) diag.Diagnostics {
	url, ok := value.(string)
	if !ok {
		return diag.Diagnostics{{Severity: diag.Error, Summary: "Google Ads SDK base URL must be a string", AttributePath: path}}
	}
	if !googleAdsSDKBaseURLPattern.MatchString(url) {
		return diag.Diagnostics{{Severity: diag.Error, Summary: "sdk_base_url: Please input a valid URL.", AttributePath: path}}
	}
	return nil
}

func validateGoogleAdsSDKBaseURLLength(value interface{}, path cty.Path) diag.Diagnostics {
	url, ok := value.(string)
	if !ok {
		return diag.Diagnostics{{Severity: diag.Error, Summary: "Google Ads SDK base URL must be a string", AttributePath: path}}
	}
	if utf8.RuneCountInString(url) > 500 {
		return diag.Diagnostics{{Severity: diag.Error, Summary: "Google Ads SDK base URL must be at most 500 Unicode code points", AttributePath: path}}
	}
	return nil
}

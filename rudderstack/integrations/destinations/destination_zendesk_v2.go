package destinations

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

func init() {
	supportedSourceTypes := []string{"android", "androidKotlin", "ios", "iosSwift", "web", "unity", "amp", "cloud", "warehouse", "reactnative", "flutter", "cordova", "shopify"}
	commonProperties, commonSchema := GetCommonConfigMeta(supportedSourceTypes)

	properties := []c.ConfigProperty{
		c.Simple("rudderAccountId", "rudder_account_id"),
		c.Simple("sourceName", "source_name", c.SkipZeroValue),
		c.Simple("createUsersAsVerified", "create_users_as_verified", c.SkipZeroValue),
		c.Simple("sendGroupCallsWithoutUserId", "send_group_calls_without_user_id", c.SkipZeroValue),
		c.Simple("removeUsersFromOrganization", "remove_users_from_organization", c.SkipZeroValue),
		c.Simple("searchByExternalId", "search_by_external_id", c.SkipZeroValue),
		c.Simple("connectionMode.android", "connection_mode.0.android", c.SkipZeroValue),
		c.Simple("connectionMode.androidKotlin", "connection_mode.0.android_kotlin", c.SkipZeroValue),
		c.Simple("connectionMode.ios", "connection_mode.0.ios", c.SkipZeroValue),
		c.Simple("connectionMode.iosSwift", "connection_mode.0.ios_swift", c.SkipZeroValue),
		c.Simple("connectionMode.web", "connection_mode.0.web", c.SkipZeroValue),
		c.Simple("connectionMode.unity", "connection_mode.0.unity", c.SkipZeroValue),
		c.Simple("connectionMode.amp", "connection_mode.0.amp", c.SkipZeroValue),
		c.Simple("connectionMode.cloud", "connection_mode.0.cloud", c.SkipZeroValue),
		c.Simple("connectionMode.warehouse", "connection_mode.0.warehouse", c.SkipZeroValue),
		c.Simple("connectionMode.reactnative", "connection_mode.0.reactnative", c.SkipZeroValue),
		c.Simple("connectionMode.flutter", "connection_mode.0.flutter", c.SkipZeroValue),
		c.Simple("connectionMode.cordova", "connection_mode.0.cordova", c.SkipZeroValue),
		c.Simple("connectionMode.shopify", "connection_mode.0.shopify", c.SkipZeroValue),
	}
	properties = append(properties, commonProperties...)

	configSchema := map[string]*schema.Schema{
		"rudder_account_id": {
			Type:             schema.TypeString,
			Required:         true,
			Description:      "The RudderStack Zendesk OAuth account ID.",
			ValidateDiagFunc: c.StringMatchesRegexp("^.{1,100}$"),
		},
		"source_name": {
			Type:        schema.TypeString,
			Optional:    true,
			Description: "Source for events. Zendesk defaults to Rudder when unspecified.",
			ValidateDiagFunc: c.ValidateAll(
				c.StringMatchesRegexp("(^\\{\\{.*\\|\\|(.*)\\}\\}$)|^(.{0,100})$"),
				c.StringNotMatchesRegexp("^env[.].+"),
			),
		},
		"create_users_as_verified": {
			Type:        schema.TypeBool,
			Optional:    true,
			Description: "Create verified Zendesk users without email verification.",
		},
		"send_group_calls_without_user_id": {
			Type:        schema.TypeBool,
			Optional:    true,
			Description: "Send group calls without associating a user with a group.",
		},
		"remove_users_from_organization": {
			Type:        schema.TypeBool,
			Optional:    true,
			Description: "Allow group calls to remove users from organizations.",
		},
		"search_by_external_id": {
			Type:        schema.TypeBool,
			Optional:    true,
			Description: "Update a user's primary email instead of adding a secondary email.",
		},
		"connection_mode": {
			Type:        schema.TypeList,
			MaxItems:    1,
			Optional:    true,
			Description: "Configure cloud delivery by source type.",
			Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"android":        {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
				"android_kotlin": {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
				"ios":            {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
				"ios_swift":      {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
				"web":            {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
				"unity":          {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
				"amp":            {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
				"cloud":          {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
				"warehouse":      {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
				"reactnative":    {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
				"flutter":        {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
				"cordova":        {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
				"shopify":        {Type: schema.TypeString, Optional: true, ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$")},
			}},
		},
	}
	for key, value := range commonSchema {
		configSchema[key] = value
	}

	c.Destinations.Register("zendesk_v2", c.ConfigMeta{
		APIType:      "ZENDESK",
		Version:      2,
		Properties:   properties,
		ConfigSchema: configSchema,
	})
}

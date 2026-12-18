package destinations

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	c "github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

func init() {
	supportedSourceTypes := []string{"warehouse"}
	commonProperties, commonSchema := GetCommonConfigMeta(supportedSourceTypes)

	properties := []c.ConfigProperty{
		c.Simple("rudderAccountId", "rudder_account_id"),
		c.Simple("connectionMode.warehouse", "connection_mode.0.warehouse", c.SkipZeroValue),
	}

	properties = append(properties, commonProperties...)

	s := map[string]*schema.Schema{
		"rudder_account_id": {
			Type:             schema.TypeString,
			Required:         true,
			Description:      "ID of the RudderStack account that holds the Customer.io credentials (site ID, API key, App API key and region).",
			ValidateDiagFunc: c.StringMatchesRegexp("^.{1,100}$"),
		},
		"connection_mode": {
			Type:        schema.TypeList,
			MaxItems:    1,
			Optional:    true,
			Description: "Configure the connection mode for Customer.io Audience.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"warehouse": {
						Type:             schema.TypeString,
						Optional:         true,
						ValidateDiagFunc: c.StringMatchesRegexp("^(cloud)$"),
					},
				},
			},
		},
	}

	for key, value := range commonSchema {
		s[key] = value
	}

	c.Destinations.Register("customerio_audience_v2", c.ConfigMeta{
		APIType:      "CUSTOMERIO_AUDIENCE",
		Version:      2,
		Properties:   properties,
		ConfigSchema: s,
	})
}

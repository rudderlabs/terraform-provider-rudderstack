package rudderstack

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

func resourceSource(cm configs.ConfigMeta) *schema.Resource {
	return &schema.Resource{
		Schema:        resourceSourceSchema(cm),
		CreateContext: resourceSourceCreate(cm),
		ReadContext:   resourceSourceRead(cm),
		UpdateContext: resourceSourceUpdate(cm),
		DeleteContext: resourceSourceDelete(cm),
		Importer: &schema.ResourceImporter{
			StateContext: resourceSourceImportState(cm),
		},
	}
}

func resourceSourceSchema(cm configs.ConfigMeta) map[string]*schema.Schema {
	s := map[string]*schema.Schema{
		"id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"name": {
			Type:        schema.TypeString,
			Required:    true,
			Description: "Human readable name of the source. The value has to be unique across all sources.",
		},
		"enabled": {
			Type:     schema.TypeBool,
			Optional: true,
			Default:  true,
			Description: "An enabled source allows data to be read from it. For event stream sources " +
				"this controls wether events can be sent to that source by various SDKs.",
		},
		"write_key": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The write key that identifies the source in RudderStack data plane.",
		},
		"created_at": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Time when the resource was created, in ISO 8601 format.",
		},
		"updated_at": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "Time when the resource was last updated, in ISO 8601 format.",
		},
	}

	if !cm.SkipConfig {
		s["config"] = &schema.Schema{
			Type:     schema.TypeList,
			Optional: cm.SkipConfig,
			Required: !cm.SkipConfig,
			Description: "Source specific configuration. Check the nested block documenation " +
				"for more information.",
			MaxItems: 1,
			Elem: &schema.Resource{
				Schema: cm.ConfigSchema,
			},
		}
	}

	if cm.SettingsSchema != nil {
		s["settings"] = &schema.Schema{
			Type:        schema.TypeList,
			Optional:    true,
			MaxItems:    1,
			Description: "Source settings for geo enrichment and event retry storage.",
			Elem: &schema.Resource{
				Schema: cm.SettingsSchema,
			},
		}
	}

	return s
}

func resourceSourceCreate(cm configs.ConfigMeta) schema.CreateContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
		c, ok := m.(*Client)
		if !ok {
			return diag.FromErr(fmt.Errorf("API client is not configured"))
		}

		source := &client.Source{}
		err := populateSourceFromState(cm, source, d)
		if err != nil {
			return diag.FromErr(err)
		}

		source, err = c.Sources.Create(ctx, source)
		if err != nil {
			return diag.FromErr(fmt.Errorf("could not create source: %w", err))
		}

		d.SetId(source.ID)

		return resourceSourceRead(cm)(ctx, d, m)
	}
}

func resourceSourceRead(cm configs.ConfigMeta) schema.ReadContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
		c, ok := m.(*Client)
		if !ok {
			return diag.FromErr(fmt.Errorf("API client is not configured"))
		}

		id := d.Id()

		source, err := c.Sources.Get(ctx, id)
		if err != nil {
			return diag.FromErr(err)
		}

		storeSourceToState(cm, source, d)

		return diag.Diagnostics{}
	}
}

func resourceSourceUpdate(cm configs.ConfigMeta) schema.UpdateContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
		c, ok := m.(*Client)
		if !ok {
			return diag.FromErr(fmt.Errorf("API client is not configured"))
		}

		source := &client.Source{}
		err := populateSourceFromState(cm, source, d)
		if err != nil {
			return diag.FromErr(err)
		}

		source, err = c.Sources.Update(ctx, source)
		if err != nil {
			return diag.FromErr(fmt.Errorf("could not create source: %w", err))
		}

		d.SetId(source.ID)

		return resourceSourceRead(cm)(ctx, d, m)
	}
}

func resourceSourceDelete(cm configs.ConfigMeta) schema.DeleteContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
		c, ok := m.(*Client)
		if !ok {
			return diag.FromErr(fmt.Errorf("API client is not configured"))
		}

		if err := c.Sources.Delete(ctx, d.Id()); err != nil {
			return diag.FromErr(err)
		}

		d.SetId("")
		return diag.Diagnostics{}
	}
}

func resourceSourceImportState(cm configs.ConfigMeta) schema.StateContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, m interface{}) ([]*schema.ResourceData, error) {
		diagnostics := resourceSourceRead(cm)(ctx, d, m)
		if diagnostics.HasError() {
			for _, diagnostic := range diagnostics {
				if diagnostic.Severity == diag.Error {
					return nil, fmt.Errorf("could not import connection: %s", diagnostic.Summary)
				}
			}
		}
		return []*schema.ResourceData{d}, nil
	}
}

func populateSourceFromState(cm configs.ConfigMeta, source *client.Source, d *schema.ResourceData) error {
	source.ID = d.Id()
	source.Type = cm.APIType
	source.Name = d.Get("name").(string)
	source.IsEnabled = d.Get("enabled").(bool)

	if c := d.Get("config"); c != nil {
		state, err := json.Marshal(c)
		if err != nil {
			return err
		}
		apiConfig, err := cm.StateToAPI(string(state))
		if err != nil {
			return err
		}
		source.Config = json.RawMessage(apiConfig)
	}
	if source.Config == nil {
		// SkipConfig sources have no config attribute; a nil config is sent as null,
		// which definitions with a config schema (e.g. webhook) reject as "must be object".
		source.Config = json.RawMessage("{}")
	}
	if cm.SettingsSchema != nil {
		if s, _ := d.Get("settings").([]interface{}); len(s) > 0 {
			state, err := json.Marshal(s[0])
			if err != nil {
				return err
			}
			apiSettings, err := cm.SettingsStateToAPI(string(state))
			if err != nil {
				return err
			}
			var settingsMap map[string]interface{}
			if err := json.Unmarshal([]byte(apiSettings), &settingsMap); err != nil {
				return err
			}
			if v, ok := settingsMap["geoEnrichmentEnabled"]; ok {
				geo := v.(bool)
				source.GeoEnrichmentEnabled = &geo
			}
			if v, ok := settingsMap["transient"]; ok {
				transient := v.(bool)
				source.Transient = &transient
			}
		}
	}

	return nil
}

func storeSourceToState(cm configs.ConfigMeta, source *client.Source, d *schema.ResourceData) error {
	d.SetId(source.ID)
	if err := d.Set("name", source.Name); err != nil {
		return err
	}
	if err := d.Set("enabled", source.IsEnabled); err != nil {
		return err
	}
	if err := d.Set("write_key", source.WriteKey); err != nil {
		return err
	}
	if source.CreatedAt != nil {
		createdAt := source.CreatedAt.Format(time.RFC3339)
		if err := d.Set("created_at", createdAt); err != nil {
			return err
		}
	}
	if source.UpdatedAt != nil {
		updatedAt := source.UpdatedAt.Format(time.RFC3339)
		if err := d.Set("updated_at", updatedAt); err != nil {
			return err
		}
	}

	state, err := cm.APIToState(string(source.Config))
	if err != nil {
		return err
	}

	properties := make(map[string]interface{})
	if err := json.Unmarshal([]byte(state), &properties); err != nil {
		return err
	}

	if err := storeSettingsToState(cm, source, d); err != nil {
		return err
	}

	if cm.SkipConfig {
		return nil
	}

	if len(properties) > 0 {
		if err := d.Set("config", []interface{}{properties}); err != nil {
			return err
		}
	} else {
		if err := d.Set("config", []interface{}{}); err != nil {
			return err
		}
	}

	return nil
}

func storeSettingsToState(cm configs.ConfigMeta, source *client.Source, d *schema.ResourceData) error {
	if cm.SettingsSchema == nil {
		return nil
	}

	existing := d.Get("settings").([]interface{})

	// Skip when the user has no settings block AND the API only returned default values.
	// The API always echoes geoEnrichmentEnabled=false and transient=false even when never set,
	// so we must not write these defaults into state — they would cause perpetual drift.
	// API defaults: GeoEnrichmentEnabled=false, Transient=false (Transient=false → temporarily_store_events_for_retries=true).
	apiGeoIsDefault := source.GeoEnrichmentEnabled == nil || !*source.GeoEnrichmentEnabled
	apiTransientIsDefault := source.Transient == nil || !*source.Transient
	if len(existing) == 0 && apiGeoIsDefault && apiTransientIsDefault {
		return nil
	}

	settingsAPIMap := map[string]interface{}{}
	if source.GeoEnrichmentEnabled != nil {
		settingsAPIMap["geoEnrichmentEnabled"] = *source.GeoEnrichmentEnabled
	}
	if source.Transient != nil {
		settingsAPIMap["transient"] = *source.Transient
	}
	settingsJSON, err := json.Marshal(settingsAPIMap)
	if err != nil {
		return err
	}
	settingsState, err := cm.SettingsAPIToState(string(settingsJSON))
	if err != nil {
		return err
	}
	var settingsProperties map[string]interface{}
	if err := json.Unmarshal([]byte(settingsState), &settingsProperties); err != nil {
		return err
	}
	if len(settingsProperties) > 0 {
		return d.Set("settings", []interface{}{settingsProperties})
	}
	return d.Set("settings", []interface{}{})
}

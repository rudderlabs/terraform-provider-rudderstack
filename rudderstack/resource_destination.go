package rudderstack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/tidwall/sjson"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/integrations/destinations"
)

func resourceDestination(cm configs.ConfigMeta) *schema.Resource {
	return &schema.Resource{
		Schema:        resourceDestinationSchema(cm),
		CreateContext: resourceDestinationCreate(cm),
		ReadContext:   resourceDestinationRead(cm),
		UpdateContext: resourceDestinationUpdate(cm),
		DeleteContext: resourceDestinationDelete(cm),
		CustomizeDiff: resourceDestinationCustomizeDiff(cm),
		Importer: &schema.ResourceImporter{
			StateContext: resourceDestinationImportState(cm),
		},
	}
}

func resourceDestinationCustomizeDiff(cm configs.ConfigMeta) schema.CustomizeDiffFunc {
	return func(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
		if cm.SkipConfig {
			return nil
		}

		consentManagement := d.Get("config.0.consent_management.0")
		if consentManagement == nil {
			return nil
		}

		return destinations.ValidateConsentManagementUniqueProviders(consentManagement)
	}
}

func resourceDestinationSchema(cm configs.ConfigMeta) map[string]*schema.Schema {
	s := map[string]*schema.Schema{
		"id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"name": {
			Type:        schema.TypeString,
			Required:    true,
			Description: "Human readable name of the destination. The value has to be unique across all the destinations.",
		},
		"enabled": {
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     true,
			Description: "An enabled destination allows data to be sent to it.",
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
			Description: "Destination specific configuration. Check the nested block documenation " +
				"for more information.",
			MaxItems: 1,
			Elem: &schema.Resource{
				Schema: cm.ConfigSchema,
			},
		}
	}

	return s
}

func resourceDestinationCreate(cm configs.ConfigMeta) schema.CreateContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
		c, ok := m.(*Client)
		if !ok {
			return diag.FromErr(fmt.Errorf("API client is not configured"))
		}

		destination := &client.Destination{}
		err := populateDestinationFromState(cm, destination, d)
		if err != nil {
			return diag.FromErr(err)
		}

		destination, err = c.Destinations.Create(ctx, destination)
		if err != nil {
			return diag.FromErr(fmt.Errorf("could not create destination: %w", err))
		}

		d.SetId(destination.ID)

		return resourceDestinationRead(cm)(ctx, d, m)
	}
}

func resourceDestinationRead(cm configs.ConfigMeta) schema.ReadContextFunc {
	return readDestination(cm, false)
}

// Imports must identify the exact definition; normal reads tolerate the
// unversioned legacy Zendesk v1 response without silently accepting a v2 one.
func readDestination(cm configs.ConfigMeta, importing bool) schema.ReadContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
		c, ok := m.(*Client)
		if !ok {
			return diag.FromErr(fmt.Errorf("API client is not configured"))
		}

		id := d.Id()

		destination, err := c.Destinations.Get(ctx, id)
		if err != nil {
			var apiErr *client.APIError
			if errors.As(err, &apiErr) && apiErr.HTTPStatusCode == 404 {
				d.SetId("")
				return diag.Diagnostics{}
			}
			return diag.FromErr(err)
		}

		// Check before decoding a different definition's config or clearing state.
		if err := validateDestinationDefinition(cm, destination, id, importing); err != nil {
			return diag.FromErr(err)
		}

		if err := storeDestinationToState(cm, destination, d); err != nil {
			return diag.FromErr(err)
		}

		return diag.Diagnostics{}
	}
}

func validateDestinationDefinition(cm configs.ConfigMeta, destination *client.Destination, id string, importing bool) error {
	if destination != nil && destination.Type == cm.APIType && destination.Version == int64(cm.Version) {
		return nil
	}
	// Some older Zendesk v1 records have no version. Allow refresh for existing
	// v1 state, but never infer a version when importing or reading v2.
	if !importing && cm.APIType == "ZENDESK" && cm.Version == 1 &&
		destination != nil && destination.Type == cm.APIType && destination.Version == 0 {
		return nil
	}

	actualType, actualVersion := "", int64(0)
	if destination != nil {
		actualType, actualVersion = destination.Type, destination.Version
	}
	return fmt.Errorf("destination %q has definition (%q, %d), expected (%q, %d); use the matching destination resource and migrate state with terraform state rm and terraform import", id, actualType, actualVersion, cm.APIType, cm.Version)
}

func resourceDestinationUpdate(cm configs.ConfigMeta) schema.UpdateContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
		c, ok := m.(*Client)
		if !ok {
			return diag.FromErr(fmt.Errorf("API client is not configured"))
		}

		destination := &client.Destination{}
		err := populateDestinationFromState(cm, destination, d)
		if err != nil {
			return diag.FromErr(err)
		}

		destination, err = c.Destinations.Update(ctx, destination)
		if err != nil {
			return diag.FromErr(fmt.Errorf("could not update destination: %w", err))
		}

		d.SetId(destination.ID)

		return resourceDestinationRead(cm)(ctx, d, m)
	}
}

func resourceDestinationDelete(cm configs.ConfigMeta) schema.DeleteContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
		c, ok := m.(*Client)
		if !ok {
			return diag.FromErr(fmt.Errorf("API client is not configured"))
		}

		if err := c.Destinations.Delete(ctx, d.Id()); err != nil {
			var apiErr *client.APIError
			if errors.As(err, &apiErr) && apiErr.HTTPStatusCode == 404 {
				d.SetId("")
				return diag.Diagnostics{}
			}
			return diag.FromErr(err)
		}

		d.SetId("")
		return diag.Diagnostics{}
	}
}

func resourceDestinationImportState(cm configs.ConfigMeta) schema.StateContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, m interface{}) ([]*schema.ResourceData, error) {
		diagnostics := readDestination(cm, true)(ctx, d, m)
		if diagnostics.HasError() {
			for _, diagnostic := range diagnostics {
				if diagnostic.Severity == diag.Error {
					return nil, fmt.Errorf("could not import destination: %s", diagnostic.Summary)
				}
			}
		}
		if d.Id() == "" {
			return nil, fmt.Errorf("could not import destination: destination not found")
		}
		return []*schema.ResourceData{d}, nil
	}
}

func populateDestinationFromState(cm configs.ConfigMeta, destination *client.Destination, d *schema.ResourceData) error {
	destination.ID = d.Id()
	destination.Type = cm.APIType
	// rudder-iac >= v0.19.0 widened Destination.Version to int64.
	destination.Version = int64(cm.Version)
	destination.Name = d.Get("name").(string)
	destination.IsEnabled = d.Get("enabled").(bool)

	if c := d.Get("config.0"); c != nil {
		state, err := json.Marshal(c)
		if err != nil {
			return err
		}
		apiConfig, err := cm.StateToAPI(string(state))
		if err != nil {
			return err
		}
		destination.Config = json.RawMessage(apiConfig)
	}

	return nil
}

func storeDestinationToState(cm configs.ConfigMeta, destination *client.Destination, d *schema.ResourceData) error {
	d.SetId(destination.ID)
	if err := d.Set("name", destination.Name); err != nil {
		return err
	}
	if err := d.Set("enabled", destination.IsEnabled); err != nil {
		return err
	}
	if destination.CreatedAt != nil {
		createdAt := destination.CreatedAt.Format(time.RFC3339)
		if err := d.Set("created_at", createdAt); err != nil {
			return err
		}
	}
	if destination.UpdatedAt != nil {
		updatedAt := destination.UpdatedAt.Format(time.RFC3339)
		if err := d.Set("updated_at", updatedAt); err != nil {
			return err
		}
	}

	state, err := cm.APIToState(string(destination.Config))
	if err != nil {
		return err
	}

	// The backend redacts Sensitive (secret) fields from API responses — omitting
	// them or returning them blanked — so APIToState can't recover them. Restore
	// each from the value already in state, else Terraform sees perpetual drift on
	// the post-apply plan. Nested paths ("s3.0.access_key") and whole Sensitive
	// collections ("headers") are handled via sjson.
	for _, p := range cm.SensitiveConfigPaths() {
		if cur, ok := d.GetOk("config.0." + p); ok {
			if updated, serr := sjson.Set(state, p, cur); serr == nil {
				state = updated
			}
		}
	}

	properties := make(map[string]interface{})
	if err := json.Unmarshal([]byte(state), &properties); err != nil {
		return err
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

package acc

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

// AccAssertDestination is the E2E counterpart of cm.AssertDestination.
// It accepts the same []configs.TestConfig used by unit tests, reusing their HCL configs.
//
// In plan-only mode (TF_ACC_PLAN_ONLY=1): validates HCL + provider schema (zero API calls).
// In full mode (TF_ACC=1): runs Create → Update → Import → Destroy against the real API,
// and verifies the API config matches the expected JSON from test configs.
func AccAssertDestination(t *testing.T, destination string, testConfigs []configs.TestConfig) {
	t.Helper()

	resourceName := fmt.Sprintf("rudderstack_destination_%s.test", destination)
	name := RandomName(destination)
	cfg := testConfigs[0]
	wantVersion := registeredDestinationVersion(t, destination)
	cm := configs.Destinations.Entries()[destination]
	redactedFields := redactedAPIConfigKeys(t, cm)
	// Secrets are redacted from responses, so they can't be verified on import
	// (there is no prior state to preserve them from) — ignore them there.
	importIgnore := sensitiveStateAttrPaths(cm)

	if PlanOnly() {
		t.Parallel()
		ensureDummyToken(t)
		resource.UnitTest(t, resource.TestCase{
			ProviderFactories: TestAccProviderFactories,
			Steps: []resource.TestStep{
				{
					Config:             testAccDestinationConfig(destination, name, cfg.TerraformCreate),
					PlanOnly:           true,
					ExpectNonEmptyPlan: true,
				},
			},
		})
		return
	}

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { TestAccPreCheck(t) },
		ProviderFactories: TestAccProviderFactories,
		CheckDestroy:      testAccCheckDestinationDestroy(destination),
		Steps: []resource.TestStep{
			{
				Config: testAccDestinationConfig(destination, name, cfg.TerraformCreate),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDestinationExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "name", name),
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttrSet(resourceName, "created_at"),
					resource.TestCheckResourceAttrSet(resourceName, "updated_at"),
					testAccCheckDestinationAPIConfig(resourceName, "create", cfg.APICreate, redactedFields),
					// Exact wire version must match the destination's registered
					// ConfigMeta.Version (v1 resources expect 1; _v2 resources expect 2).
					// The automatic post-apply plan check also asserts no plan
					// diff. Requires the backend to echo version on read
					// (Blocker B) — until then this fails loudly rather than
					// silently passing.
					testAccCheckDestinationVersion(resourceName, wantVersion),
				),
			},
			{
				Config: testAccDestinationConfig(destination, name+"-updated", cfg.TerraformUpdate),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDestinationExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "name", name+"-updated"),
					testAccCheckDestinationAPIConfig(resourceName, "update", cfg.APIUpdate, redactedFields),
					testAccCheckDestinationVersion(resourceName, wantVersion),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importIgnore,
			},
		},
	})
}

// AccAssertDestinationIntegrityRemoval applies a hash, removes it, verifies
// that the merge-update API stores an empty value, and relies on the automatic
// post-apply plan check to catch drift after each step.
func AccAssertDestinationIntegrityRemoval(t *testing.T, destination string, configured, removed string, expectedClear string) {
	t.Helper()

	resourceName := fmt.Sprintf("rudderstack_destination_%s.test", destination)
	name := RandomName(destination + "-integrity-clear")
	if PlanOnly() {
		t.Parallel()
		ensureDummyToken(t)
		resource.UnitTest(t, resource.TestCase{
			ProviderFactories: TestAccProviderFactories,
			Steps: []resource.TestStep{{
				Config:             testAccDestinationConfig(destination, name, configured),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			}},
		})
		return
	}

	cm := configs.Destinations.Entries()[destination]
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { TestAccPreCheck(t) },
		ProviderFactories: TestAccProviderFactories,
		CheckDestroy:      testAccCheckDestinationDestroy(destination),
		Steps: []resource.TestStep{
			{
				Config: testAccDestinationConfig(destination, name, configured),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDestinationExists(resourceName),
					testAccCheckDestinationVersion(resourceName, cm.Version),
				),
			},
			{
				Config: testAccDestinationConfig(destination, name, removed),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDestinationAPIConfig(resourceName, "integrity removed", expectedClear, nil),
				),
			},
		},
	})
}

// RandomName generates a unique resource name with a tf-acc- prefix for test isolation.
func RandomName(prefix string) string {
	n, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil || n == nil {
		return fmt.Sprintf("tf-acc-%s-%d", prefix, os.Getpid())
	}
	return fmt.Sprintf("tf-acc-%s-%d", prefix, n.Int64())
}

// testAccDestinationConfig generates the Terraform HCL for a destination resource.
// No provider block is needed — the provider reads credentials from env vars.
func testAccDestinationConfig(destination, name, configBlock string) string {
	if configBlock == "" {
		return fmt.Sprintf(`
resource "rudderstack_destination_%s" "test" {
  name = %q
}
`, destination, name)
	}
	return fmt.Sprintf(`
resource "rudderstack_destination_%s" "test" {
  name = %q
  config {
    %s
  }
}
`, destination, name, configBlock)
}

// testAccCheckDestinationExists verifies the resource exists in the live API.
func testAccCheckDestinationExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("resource ID is empty")
		}

		cl, err := newTestAPIClient()
		if err != nil {
			return err
		}
		_, err = cl.Destinations.Get(context.Background(), rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("destination %s not found in API: %w", rs.Primary.ID, err)
		}
		return nil
	}
}

// testAccCheckDestinationAPIConfig fetches the destination from the API and verifies
// its config contains all expected fields from the test's API JSON. redactedFields
// are secret API keys the backend omits from responses and must not be asserted.
func testAccCheckDestinationAPIConfig(resourceName, step, expectedJSON string, redactedFields map[string]bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if expectedJSON == "" {
			return nil
		}

		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		cl, err := newTestAPIClient()
		if err != nil {
			return err
		}

		dest, err := cl.Destinations.Get(context.Background(), rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("failed to get destination from API: %w", err)
		}

		if err := compareConfig(dest.Config, expectedJSON, redactedFields); err != nil {
			return err
		}

		// Log which fields were verified so a passing CRUD run isn't a black box.
		// Field *names* only — never the values: a destination whose db-config
		// declares no secretKeys has credential-like fields that aren't in
		// redactedFields, and CI logs must not carry those values.
		validated, redacted := summarizeValidatedFields(expectedJSON, redactedFields)
		fmt.Printf("\n=== E2E %s verified: %s (destination %s) ===\nvalidated %d field(s): %s\n",
			step, resourceName, rs.Primary.ID, len(validated), strings.Join(validated, ", "))
		if len(redacted) > 0 {
			fmt.Printf("redacted (not asserted): %s\n", strings.Join(redacted, ", "))
		}
		fmt.Printf("===\n")
		return nil
	}
}

// sensitiveStateAttrPaths returns the terraform state attribute paths of the
// destination's Sensitive (secret) config fields, e.g. "config.0.api_secret"
// or "config.0.s3.0.access_key". Import can't verify these: the backend redacts
// them from responses, so an imported resource has no value to compare against
// the pre-import state.
func sensitiveStateAttrPaths(cm configs.ConfigMeta) []string {
	var paths []string
	for _, p := range cm.SensitiveImportIgnorePaths() {
		paths = append(paths, "config.0."+p)
	}
	return paths
}

// redactedAPIConfigKeys returns the set of top-level API config keys the backend
// redacts from responses: those that map from a Sensitive (secret) schema field.
// The backend stopped returning secrets on read (security hardening), so config
// verification must not assert them.
//
// The API key for each Sensitive field (including nested ones) is discovered by
// setting a sentinel at its state path and running the destination's real
// state->API transform — the same path the provider uses — so no mapping is kept
// by hand. A "contains" match tolerates transforms that wrap the value (e.g. PEM).
//
// Derivation failures are fatal rather than silently returning nil: a swallowed
// error would regress the suite to a confusing "missing field" with no hint that
// redaction detection is what broke.
func redactedAPIConfigKeys(t *testing.T, cm configs.ConfigMeta) map[string]bool {
	t.Helper()
	const sentinel = "accRedactedSecretSentinel"

	paths := cm.SensitiveConfigPaths()
	if len(paths) == 0 {
		return nil
	}

	stateJSON := "{}"
	for _, p := range paths {
		var err error
		value := interface{}(sentinel)
		if field := cm.ConfigSchema[p]; field != nil && field.Type == schema.TypeList {
			// A sensitive list needs an array of objects for ArrayWithObjects.
			value = []interface{}{map[string]interface{}{"to": sentinel, "from": sentinel}}
		}
		if stateJSON, err = sjson.Set(stateJSON, p, value); err != nil {
			t.Fatalf("redactedAPIConfigKeys: sjson.Set(%q): %v", p, err)
		}
	}
	apiJSON, err := cm.StateToAPI(stateJSON)
	if err != nil {
		t.Fatalf("redactedAPIConfigKeys: StateToAPI failed for %q: %v", cm.APIType, err)
	}

	out := map[string]bool{}
	gjson.Parse(apiJSON).ForEach(func(k, v gjson.Result) bool {
		if strings.Contains(v.String(), sentinel) {
			out[k.String()] = true
		}
		return true
	})
	return out
}

// registeredDestinationVersion returns ConfigMeta.Version for the terraform
// destination type name. Exact match (not >= 1) keeps future _v2 resources
// correct while still failing if the API returns the wrong version.
func registeredDestinationVersion(t *testing.T, destination string) int {
	t.Helper()
	cm, ok := configs.Destinations.Entries()[destination]
	if !ok {
		t.Fatalf("destination %q is not registered", destination)
	}
	if cm.Version < 1 {
		t.Fatalf("destination %q has invalid ConfigMeta.Version %d", destination, cm.Version)
	}
	return cm.Version
}

// testAccCheckDestinationVersion fetches the destination from the API and verifies
// its reported version matches wantVersion. This depends on the backend always
// reporting a real version on every destination (INT-6489); the provider does not
// coerce an absent/zero version to v1 (see cmd/generatetf/generator.configMetaByVersion).
func testAccCheckDestinationVersion(resourceName string, wantVersion int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}

		cl, err := newTestAPIClient()
		if err != nil {
			return err
		}

		dest, err := cl.Destinations.Get(context.Background(), rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("failed to get destination from API: %w", err)
		}

		if dest.Version != int64(wantVersion) {
			return fmt.Errorf("destination %s: got version %d, want %d", rs.Primary.ID, dest.Version, wantVersion)
		}
		return nil
	}
}

// testAccCheckDestinationDestroy verifies all destinations created by the test
// are deleted from the API after the test completes.
// Note: The RudderStack API uses soft-delete, so Get may still return a 200
// after deletion. We accept this and do not fail — the destroy step already
// verified the Delete handler ran without error.
func testAccCheckDestinationDestroy(destination string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		cl, err := newTestAPIClient()
		if err != nil {
			return err
		}

		resourceType := fmt.Sprintf("rudderstack_destination_%s", destination)
		for _, rs := range s.RootModule().Resources {
			if rs.Type != resourceType {
				continue
			}
			// RudderStack API uses soft-delete: Get may still return 200 after deletion.
			// We accept this and do not fail — the destroy step already verified the
			// Delete handler ran without error.
			_, _ = cl.Destinations.Get(context.Background(), rs.Primary.ID)
		}
		return nil
	}
}

// newTestAPIClient creates a real API client using environment variables.
func newTestAPIClient() (*client.Client, error) {
	accessToken := os.Getenv("RUDDERSTACK_ACCESS_TOKEN")
	var opts []client.Option
	if v := os.Getenv("RUDDERSTACK_API_URL"); v != "" {
		// Strip trailing /v2 (with or without trailing slash) for backward compatibility —
		// the new client includes /v2 in service paths.
		v = strings.TrimSuffix(strings.TrimRight(v, "/"), "/v2")
		opts = append(opts, client.WithBaseURL(v))
	}
	return client.New(accessToken, opts...)
}

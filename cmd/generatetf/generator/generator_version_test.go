package generator

import (
	"bytes"
	"encoding/json"
	"log"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack/configs"
)

// These tests exercise configMeta and configMetaByVersion directly (whitebox,
// package generator) against small, self-contained registries — not the real,
// process-global configs.Destinations/configs.Sources populated by every
// integration's init().

func TestConfigMeta_FirstMatchOnAPIType(t *testing.T) {
	entries := map[string]configs.ConfigMeta{
		"javascript": {APIType: "Javascript"},
		"http":       {APIType: "HTTP"},
	}

	terraformType, cm := configMeta(entries, "HTTP")
	require.NotNil(t, cm)
	assert.Equal(t, "http", terraformType)
	assert.Equal(t, "HTTP", cm.APIType)
}

func TestConfigMeta_NoMatch(t *testing.T) {
	entries := map[string]configs.ConfigMeta{
		"http": {APIType: "HTTP"},
	}

	terraformType, cm := configMeta(entries, "Unknown")
	assert.Nil(t, cm)
	assert.Empty(t, terraformType)
}

func TestConfigMetaByVersion_MatchesExactAPITypeAndVersion(t *testing.T) {
	entries := map[string]configs.ConfigMeta{
		"braze":    {APIType: "BRAZE", Version: 1},
		"braze_v2": {APIType: "BRAZE", Version: 2},
	}

	t.Run("v1", func(t *testing.T) {
		terraformType, cm := configMetaByVersion(entries, "BRAZE", 1)
		require.NotNil(t, cm)
		assert.Equal(t, "braze", terraformType)
		assert.Equal(t, 1, cm.Version)
	})

	t.Run("v2", func(t *testing.T) {
		terraformType, cm := configMetaByVersion(entries, "BRAZE", 2)
		require.NotNil(t, cm)
		assert.Equal(t, "braze_v2", terraformType)
		assert.Equal(t, 2, cm.Version)
	})
}

func TestConfigMetaByVersion_MismatchedVersionIsSkipped(t *testing.T) {
	// A destination reporting a version with no matching registry entry is
	// skipped by the caller — this provider relies on the API always reporting
	// a real version (INT-6489); it does not coerce an absent/zero version to v1.
	entries := map[string]configs.ConfigMeta{
		"braze": {APIType: "BRAZE", Version: 1},
	}

	terraformType, cm := configMetaByVersion(entries, "BRAZE", 3)
	assert.Nil(t, cm)
	assert.Empty(t, terraformType)
}

func TestConfigMetaByVersion_ZeroVersionDoesNotCoerceToV1(t *testing.T) {
	entries := map[string]configs.ConfigMeta{
		"braze": {APIType: "BRAZE", Version: 1},
	}

	// dst.Version == 0 (e.g. an old API record that hasn't been backfilled by
	// the backend yet) does not match the v1 entry: no implicit coercion.
	terraformType, cm := configMetaByVersion(entries, "BRAZE", 0)
	assert.Nil(t, cm)
	assert.Empty(t, terraformType)
}

func TestConfigMetaByVersion_UnknownAPIType(t *testing.T) {
	entries := map[string]configs.ConfigMeta{
		"braze": {APIType: "BRAZE", Version: 1},
	}

	terraformType, cm := configMetaByVersion(entries, "UNKNOWN", 1)
	assert.Nil(t, cm)
	assert.Empty(t, terraformType)
}

func TestUnsupportedDestinationReason(t *testing.T) {
	entries := map[string]configs.ConfigMeta{
		"braze":    {APIType: "BRAZE", Version: 1},
		"braze_v2": {APIType: "BRAZE", Version: 2},
	}

	t.Run("unknown api type", func(t *testing.T) {
		got := unsupportedDestinationReason(entries, "UNKNOWN", 1)
		assert.Equal(t, "type 'UNKNOWN' is not supported", got)
	})

	t.Run("unsupported nonzero version", func(t *testing.T) {
		got := unsupportedDestinationReason(entries, "BRAZE", 3)
		assert.Equal(t, "type 'BRAZE' version 3 is not supported (available versions: 1, 2)", got)
	})

	t.Run("zero version", func(t *testing.T) {
		got := unsupportedDestinationReason(entries, "BRAZE", 0)
		assert.Equal(t, "type 'BRAZE' version 0 is not supported (available versions: 1, 2)", got)
	})
}

func TestGenerateTerraform_LogsVersionMismatch(t *testing.T) {
	buf := captureLogger(t)

	destinations := []client.Destination{
		{ID: "id-braze", Name: "braze", Type: "BRAZE", Version: 0},
	}

	data, err := GenerateTerraform(nil, destinations, nil, nil, nil)
	require.NoError(t, err)
	assert.Empty(t, string(data))
	assert.Contains(t, buf.String(), "could not generate resource block for destination 'id-braze': type 'BRAZE' version 0 is not supported (available versions: 1)")
}

func TestGenerateImportScript_LogsVersionMismatch(t *testing.T) {
	buf := captureLogger(t)

	destinations := []client.Destination{
		{ID: "id-braze", Name: "braze", Type: "BRAZE", Version: 3},
	}

	data, err := GenerateImportScript(nil, destinations, nil, nil, nil)
	require.NoError(t, err)
	assert.Empty(t, string(data))
	assert.Contains(t, buf.String(), "skipping destination 'id-braze': type 'BRAZE' version 3 is not supported (available versions: 1)")
}

func TestGenerateHTTPVersionsWithMixedEventOverrides(t *testing.T) {
	// The v2 registry entry is provided by the integration. Only exercise its
	// conversion and schema here; registering it belongs to the integration.
	v1Type, v1 := configMetaByVersion(configs.Destinations.Entries(), "HTTP", 1)
	require.NotNil(t, v1)
	assert.Equal(t, "http", v1Type)
	v2Type, v2 := configMetaByVersion(configs.Destinations.Entries(), "HTTP", 2)
	require.NotNil(t, v2, "HTTP v2 must be registered before generating its config")
	assert.Equal(t, "http_v2", v2Type)

	sources := []client.Source{{ID: "src-http-v2", Name: "source", Type: "Javascript"}}
	destinations := []client.Destination{
		{
			ID: "dst-http-v1", Name: "legacy", Type: "HTTP", Version: 1,
			Config: json.RawMessage(`{"apiUrl":"https://example.com/v1","method":"POST","format":"JSON","maxBatchSize":"50"}`),
		},
		{
			ID: "dst-http-v2", Name: "modern", Type: "HTTP", Version: 2,
			Config: json.RawMessage(`{
				"apiUrl":"https://example.com/v2", "method":"POST", "format":"JSON",
				"requestBodyTemplate":"$$.events", "maxBatchSize":"50", "headers":[{"to":"Authorization","from":"secret-token"}],
				"eventOverrides":[
					{"name":"body", "events":["Signup","Login"], "requestBodyTemplate":"$$.events[0]"},
					{"name":"query", "events":["Checkout"], "queryParams":[{"to":"source","from":"'web'"}]},
						{"name":"clear", "events":["Clear"], "queryParams":[]},
					{"name":"path", "events":["Purchase"], "pathParams":[{"path":"orders"}], "maxBatchSize":"1"},
					{"name":"second query", "events":["Delete"], "queryParams":[{"to":"source","from":"mobile"}]}
				]
			}`),
		},
	}
	connections := []client.Connection{
		{ID: "cnxn-v1", SourceID: sources[0].ID, DestinationID: destinations[0].ID},
		{ID: "cnxn-v2", SourceID: sources[0].ID, DestinationID: destinations[1].ID},
	}

	data, err := GenerateTerraform(sources, destinations, connections, nil, nil)
	require.NoError(t, err)
	_, diags := hclsyntax.ParseConfig(data, "generated.tf", hcl.Pos{Line: 1, Column: 1})
	require.False(t, diags.HasErrors(), "%s\n%s", diags.Error(), data)
	output := string(data)
	assert.Contains(t, output, `resource "rudderstack_destination_http" "dst_dst-http-v1"`)
	assert.Contains(t, output, `resource "rudderstack_destination_http_v2" "dst_dst-http-v2"`)
	assert.Contains(t, output, `"$$.events"`)
	assert.Contains(t, output, `event_overrides {`)
	assert.NotContains(t, output, "secret-token")
	assert.NotContains(t, output, "Authorization")
	assert.NotContains(t, output, "headers =")
	for _, field := range []string{`"Signup", "Login"`, `"$$.events[0]"`, `"'web'"`, `"orders"`, `"1"`, `"mobile"`} {
		assert.Contains(t, output, field)
	}
	assert.Contains(t, output, `query_params = []`)
	assert.NotContains(t, output, `max_batch_size       = ""`)
	names := []string{`"body"`, `"query"`, `"clear"`, `"path"`, `"second query"`}
	for i := 1; i < len(names); i++ {
		assert.Less(t, strings.Index(output, names[i-1]), strings.Index(output, names[i]))
	}
	assert.Contains(t, output, `rudderstack_destination_http_v2.dst_dst-http-v2.id`)

	imports, err := GenerateImportScript(sources, destinations, connections, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, strings.Join([]string{
		`terraform import "rudderstack_source_javascript.src_src-http-v2" "src-http-v2"`,
		`terraform import "rudderstack_destination_http.dst_dst-http-v1" "dst-http-v1"`,
		`terraform import "rudderstack_destination_http_v2.dst_dst-http-v2" "dst-http-v2"`,
		`terraform import "rudderstack_connection.cnxn_cnxn-v1" "cnxn-v1"`,
		`terraform import "rudderstack_connection.cnxn_cnxn-v2" "cnxn-v2"`,
	}, "\n"), string(imports))
}

func captureLogger(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := logger
	logger = log.New(&buf, "", 0)
	t.Cleanup(func() { logger = prev })
	return &buf
}

package generator

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCtyValueHeterogeneousObjectLists(t *testing.T) {
	items := []interface{}{
		map[string]interface{}{
			"name": "body", "events": []interface{}{"Signup", "Login"},
			"request_body_template": "$$.events[0]",
		},
		map[string]interface{}{
			"name": "query", "events": []interface{}{"Checkout"},
			"query_params": []interface{}{map[string]interface{}{"to": "source", "from": "'web'"}},
		},
		map[string]interface{}{
			"name": "path", "events": []interface{}{"Purchase"},
			"path_params":    []interface{}{map[string]interface{}{"path": "orders"}},
			"max_batch_size": "1",
		},
		map[string]interface{}{
			"name": "empty query", "events": []interface{}{"Delete"},
			"query_params": []interface{}{},
		},
	}

	value := ctyValue(items)
	require.True(t, value.Type().IsTupleType())
	require.Len(t, value.AsValueSlice(), len(items))
	body := hclwrite.NewEmptyFile().Body()
	body.SetAttributeValue("event_overrides", value)
	output := body.BuildTokens(nil).Bytes()
	_, diags := hclsyntax.ParseConfig(output, "overrides.tf", hcl.Pos{Line: 1, Column: 1})
	require.False(t, diags.HasErrors(), "%s\n%s", diags.Error(), output)
	text := string(output)
	for _, field := range []string{`"$$.events[0]"`, `query_params = []`, `"1"`, `"orders"`, `"source"`, `"Signup", "Login"`} {
		assert.Contains(t, text, field)
	}
	names := []string{`"body"`, `"query"`, `"path"`, `"empty query"`}
	for i := 1; i < len(names); i++ {
		assert.Less(t, strings.Index(text, names[i-1]), strings.Index(text, names[i]))
	}
}

func TestDecodeCustomerIOAudienceID(t *testing.T) {
	cases := []struct {
		name    string
		in      string
		wantID  int64
		wantErr bool
	}{
		{name: "valid int audienceId", in: `{"audienceId": 16}`, wantID: 16},
		{name: "zero audienceId", in: `{"audienceId": 0}`, wantID: 0},
		{name: "missing audienceId", in: `{}`, wantErr: true},
		{name: "string audienceId", in: `{"audienceId": "abc"}`, wantErr: true},
		// Reject fractional audienceId — int64(42.5) would silently truncate.
		{name: "fractional audienceId", in: `{"audienceId": 42.5}`, wantErr: true},
		{name: "invalid JSON", in: `not json`, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeCustomerIOAudienceID(json.RawMessage(tc.in))
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v, wantErr=%v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if got != tc.wantID {
				t.Errorf("audienceId = %d, want %d", got, tc.wantID)
			}
		})
	}
}

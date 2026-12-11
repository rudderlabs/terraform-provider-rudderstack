package destinations_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/rudderlabs/terraform-provider-rudderstack/rudderstack"
)

func TestHTTPV2DuplicateMessageTypes(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProviderFactories: map[string]func() (*schema.Provider, error){"rudderstack": func() (*schema.Provider, error) {
			return &schema.Provider{ResourcesMap: map[string]*schema.Resource{"rudderstack_destination_http_v2": rudderstack.New().ResourcesMap["rudderstack_destination_http_v2"]},
				ConfigureContextFunc: func(_ context.Context, _ *schema.ResourceData) (interface{}, diag.Diagnostics) { return nil, nil }}, nil
		}},
		Steps: []resource.TestStep{{PlanOnly: true, Config: `resource "rudderstack_destination_http_v2" "test" {
			name = "test"
			config {
				api_url = "https://example.com"
				authentication_enabled = false
				method = "POST"
				format = "FORM"
				supported_message_types = ["track", "track"]
				request_body_template = "$$.events"
			}
		}`, ExpectError: regexp.MustCompile("supported_message_types contains duplicate")}},
	})
}

func TestHTTPV2ComputedPlanValues(t *testing.T) {
	for _, tc := range []struct{ name, extra string }{
		{"computed account", "authentication_enabled = true\nrudder_account_id = terraform_data.account.id\nformat = \"FORM\""},
		{"computed batch", "authentication_enabled = false\nformat = \"JSON\"\nmax_batch_size = terraform_data.batch.output"},
		{"empty query clears inherited", "authentication_enabled = false\nformat = \"FORM\"\nquery_params = [{to = \"region\", from = \"west\"}]\nevent_overrides {\n name = \"clear\"\nevents = [\"track\"]\nquery_params = []\n }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resource.UnitTest(t, resource.TestCase{
				ProviderFactories: map[string]func() (*schema.Provider, error){"rudderstack": func() (*schema.Provider, error) {
					return &schema.Provider{
						ResourcesMap:         map[string]*schema.Resource{"rudderstack_destination_http_v2": rudderstack.New().ResourcesMap["rudderstack_destination_http_v2"]},
						ConfigureContextFunc: func(_ context.Context, _ *schema.ResourceData) (interface{}, diag.Diagnostics) { return nil, nil },
					}, nil
				}},
				Steps: []resource.TestStep{{PlanOnly: true, Config: fmt.Sprintf(`resource "terraform_data" "account" { input = "account-id" }
					resource "terraform_data" "batch" { input = "50" }
					resource "rudderstack_destination_http_v2" "test" {
					name = "test"
					config {
					api_url = "https://example.com"
					method = "POST"
					supported_message_types = ["track"]
					request_body_template = "$$.events"
					%s
					}
				}`, tc.extra), ExpectNonEmptyPlan: true}},
			})
		})
	}
}

func TestHTTPV2ConditionalPlanValidation(t *testing.T) {
	for _, tc := range []struct {
		name, extra, message string
	}{
		{"auth requires account", "authentication_enabled = true\nformat = \"FORM\"", "rudder_account_id is required"},
		{"JSON requires batch", "authentication_enabled = false\nformat = \"JSON\"", "max_batch_size is required"},
		{"FORM cannot override batch", "authentication_enabled = false\nformat = \"FORM\"\nevent_overrides {\n name = \"x\"\n events = [\"track\"]\n max_batch_size = \"5\"\n }", "not supported for FORM"},
		{"override needs setting", "authentication_enabled = false\nformat = \"FORM\"\nevent_overrides {\n name = \"x\"\n events = [\"track\"]\n }", "must override at least one request setting"},
		{"duplicate override events", "authentication_enabled = false\nformat = \"FORM\"\nevent_overrides {\n name = \"x\"\n events = [\"track\", \"track\"]\n query_params = []\n }", "events contains duplicate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resource.UnitTest(t, resource.TestCase{
				ProviderFactories: map[string]func() (*schema.Provider, error){"rudderstack": func() (*schema.Provider, error) {
					return &schema.Provider{
						ResourcesMap:         map[string]*schema.Resource{"rudderstack_destination_http_v2": rudderstack.New().ResourcesMap["rudderstack_destination_http_v2"]},
						ConfigureContextFunc: func(_ context.Context, _ *schema.ResourceData) (interface{}, diag.Diagnostics) { return nil, nil },
					}, nil
				}},
				Steps: []resource.TestStep{{PlanOnly: true, Config: fmt.Sprintf(`resource "rudderstack_destination_http_v2" "test" {
				name = "test"
				config {
				api_url = "https://example.com"
				method = "POST"
				supported_message_types = ["track"]
				request_body_template = "$$.events"
				%s
				}
			}`, tc.extra), ExpectError: regexp.MustCompile(tc.message)}},
			})
		})
	}
}

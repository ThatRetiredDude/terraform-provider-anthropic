// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestEachGatewayManagesTelemetryDestinations(t *testing.T) {
	for name, gateway := range cloudGateways {
		for _, typeName := range []string{"anthropic_telemetry_destination", "anthropic_beta_telemetry_destination"} {
			t.Run(name+", "+typeName, func(t *testing.T) {
				routes := gateway.organization + "telemetry_destinations"
				one := routes + "/tdst_1"
				destination := map[string]any{
					"id": "tdst_1", "type": "telemetry_destination", "display_name": nil, "endpoint_url": "https://collector.example.com",
					"header_names": []string{}, "workspaces": map[string]string{"type": "all"}, "state": map[string]string{"type": "enabled"},
					"traces":          map[string]any{"content_mode": "metadata_only", "enabled": true, "endpoint_url": nil, "max_content_bytes": nil},
					"delivery_health": map[string]any{"traces": map[string]any{"last_error": nil, "last_error_at": nil, "last_success_at": nil}},
					"created_at":      "2026-12-01T00:00:00Z", "updated_at": "2026-12-01T00:00:00Z",
				}
				run := onGateway(t, gateway.block, func(r *http.Request) any {
					if r.Method == http.MethodGet && r.URL.Path == routes {
						return map[string]any{"data": []any{destination}, "next_page": nil}
					}
					return destination
				})

				typ := resourceType(t, run, typeName)
				scope := typ.(tftypes.Object).AttributeTypes["workspaces"].(tftypes.Object)
				config := with(t, typ, nil, map[string]tftypes.Value{
					"endpoint_url": tftypes.NewValue(tftypes.String, "https://collector.example.com"),
					"workspaces": tftypes.NewValue(scope, map[string]tftypes.Value{
						"all":     tftypes.NewValue(scope.AttributeTypes["all"], map[string]tftypes.Value{}),
						"include": tftypes.NewValue(scope.AttributeTypes["include"], nil),
						"exclude": tftypes.NewValue(scope.AttributeTypes["exclude"], nil),
					}),
				})

				created := run.apply(typeName, "create", null(t, typ), config, config, nil, "POST "+routes)
				readTimes(t, run, typeName, map[string]string{"destination_id": "tdst_1"})
				run.took("the data source", nil, nil, "GET "+one)
				readTimes(t, run, typeName+"s", nil)
				run.took("the list data source", nil, nil, "GET "+routes)
				run.apply(typeName, "destroy", created.NewState, null(t, typ), null(t, typ), created.Private, "DELETE "+one)
			})
		}
	}
}

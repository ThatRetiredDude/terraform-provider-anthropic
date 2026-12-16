// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package telemetry_destination_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal"
	"github.com/anthropics/terraform-provider-anthropic/internal/services/telemetry_destination"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

const (
	betaType = "anthropic_beta_telemetry_destination"

	settings = `"id": "tdst_1", "display_name": "Collector", "endpoint_url": "https://gateway.example.com",
		"header_names": ["authorization"], "headers_wo": null, "headers_wo_version": 3,
		"traces": {"content_mode": "content", "enabled": true, "endpoint_url": null, "max_content_bytes": 4096},
		"workspaces": {"all": null, "exclude": null, "include": {"workspace_ids": ["wrkspc_a", "wrkspc_b"]}},
		"created_at": "2026-12-03T00:00:00Z", "updated_at": "2026-12-04T00:00:00Z"`
	health   = `"last_error": "timeout", "last_error_at": "2026-12-05T00:00:00Z", "last_success_at": null`
	disabled = `"state": {"disabled": {"reason": {"sustained_failure": {}}}}`
)

func move(t *testing.T, from string, version int64, state string, private []byte) *tfprotov6.MoveResourceStateResponse {
	t.Helper()
	server := providerserver.NewProtocol6(internal.NewProvider("test")())()
	resp, err := server.MoveResourceState(t.Context(), &tfprotov6.MoveResourceStateRequest{
		SourceProviderAddress: "registry.terraform.io/anthropics/anthropic",
		SourceTypeName:        from,
		SourceSchemaVersion:   version,
		SourceState:           &tfprotov6.RawState{JSON: []byte(state)},
		SourcePrivate:         private,
		TargetTypeName:        "anthropic_telemetry_destination",
	})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestMoveStateKeepsWhatBothTypesHave(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		version     int64
		saved, want string
	}{
		"schema version 0": {
			version: 0,
			saved:   `"betas": ["a-beta"], "delivery_health": {` + health + `}, "state": {"disabled": {"reason": "sustained_failure"}}`,
			want:    `"delivery_health": {"traces": null}, ` + disabled,
		},
		"schema version 1": {
			version: 1,
			saved:   `"betas": ["a-beta"], "delivery_health": {"traces": {` + health + `}, ` + health + `}, ` + disabled,
			want:    `"delivery_health": {"traces": {` + health + `}}, ` + disabled,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			schema := telemetry_destination.ResourceSchema(t.Context()).Type().TerraformType(t.Context())
			want, err := tfprotov6.RawState{JSON: []byte("{" + settings + "," + test.want + "}")}.Unmarshal(schema)
			if err != nil {
				t.Fatal(err)
			}

			resp := move(t, betaType, test.version, "{"+settings+","+test.saved+"}", nil)

			if len(resp.Diagnostics) > 0 {
				t.Fatal(resp.Diagnostics[0].Detail)
			}
			got, err := resp.TargetState.Unmarshal(schema)
			if err != nil {
				t.Fatal(err)
			}
			if !got.Equal(want) {
				t.Errorf("got %s\nwant %s", got, want)
			}
		})
	}
}

func TestMoveStateKeepsWhereTheDestinationLives(t *testing.T) {
	t.Parallel()
	private, err := json.Marshal(map[string][]byte{"platform": []byte(`{"platform":"aws","aws_account_id":"123456789012"}`)})
	if err != nil {
		t.Fatal(err)
	}

	resp := move(t, betaType, 1, "{"+settings+"}", private)

	if !bytes.Equal(resp.TargetPrivate, private) {
		t.Errorf("private state is %s, want %s", resp.TargetPrivate, private)
	}
}

func TestMoveStateRefusesAnotherType(t *testing.T) {
	t.Parallel()

	resp := move(t, "anthropic_workspace", 0, `{"id": "wrkspc_a"}`, nil)

	if len(resp.Diagnostics) != 1 || resp.Diagnostics[0].Summary != "Unable to Move Resource State" {
		t.Errorf("got %v, want the move refused", resp.Diagnostics)
	}
}

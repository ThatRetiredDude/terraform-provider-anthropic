// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package betamove_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// moves holds, for each pair of types, state as the beta type saves it: what
// both types have, and what only the beta type has.
var moves = map[string]struct{ shared, betaOnly string }{
	"skill": {
		shared: `"id": "skill_1", "display_name": "notes", "deletion_protection": true, "latest_version_id": "skver_1",
			"source": "custom", "type": "skill", "source_sha256": {"notes/data.bin": "ab12"},
			"file": [{"path": "notes/SKILL.md", "content": "Take notes.", "source": null}, {"path": "notes/data.bin", "content": null, "source": "./data.bin"}],
			"created_at": "2026-12-03T00:00:00Z", "updated_at": "2026-12-04T00:00:00Z"`,
		betaOnly: `, "betas": ["a-beta"]`,
	},
	"rbac_group": {
		shared: `"id": "rbac_group_1", "name": "Research", "deletion_protection": false, "source_type": "direct", "role_ids": ["rbac_role_1"],
			"created_at": "2026-12-03T00:00:00Z", "updated_at": "2026-12-04T00:00:00Z"`,
	},
	"rbac_group_member": {
		shared: `"id": "user_1", "user_id": "user_1", "rbac_group_id": "rbac_group_1", "email": "sam@example.com", "created_at": "2026-12-03T00:00:00Z"`,
	},
}

func server() tfprotov6.ProviderServer {
	return providerserver.NewProtocol6(internal.NewProvider("test")())()
}

func schemas(t *testing.T) map[string]*tfprotov6.Schema {
	t.Helper()
	resp, err := server().GetProviderSchema(t.Context(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	return resp.ResourceSchemas
}

func move(t *testing.T, from, to string, version int64, state string, private []byte) *tfprotov6.MoveResourceStateResponse {
	t.Helper()
	resp, err := server().MoveResourceState(t.Context(), &tfprotov6.MoveResourceStateRequest{
		SourceProviderAddress: "registry.terraform.io/anthropics/anthropic",
		SourceTypeName:        from,
		SourceSchemaVersion:   version,
		SourceState:           &tfprotov6.RawState{JSON: []byte(state)},
		SourcePrivate:         private,
		TargetTypeName:        to,
	})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestFrom_keepsWhatBothTypesHave(t *testing.T) {
	t.Parallel()
	all := schemas(t)
	private, err := json.Marshal(map[string][]byte{"platform": []byte(`{"platform":"aws","aws_account_id":"123456789012"}`), "skill_name": []byte(`"notes"`)})
	if err != nil {
		t.Fatal(err)
	}
	for name, state := range moves {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			schema := all["anthropic_"+name].ValueType()
			want, err := tfprotov6.RawState{JSON: []byte("{" + state.shared + "}")}.Unmarshal(schema)
			if err != nil {
				t.Fatal(err)
			}

			resp := move(t, "anthropic_beta_"+name, "anthropic_"+name, 0, "{"+state.shared+state.betaOnly+"}", private)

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
			if !bytes.Equal(resp.TargetPrivate, private) {
				t.Errorf("private state is %s, want %s", resp.TargetPrivate, private)
			}
		})
	}
}

// From copies state unchanged, so what the beta type saves has to fit the GA type.
func TestFrom_schemasMatch(t *testing.T) {
	t.Parallel()
	all := schemas(t)
	for name := range moves {
		beta, ga := all["anthropic_beta_"+name], all["anthropic_"+name]
		if beta.Version != 0 || ga.Version != 0 {
			t.Errorf("%s: the schema versions are %d (beta) and %d (GA). From handles version 0 only: write the move for the new version first.", name, beta.Version, ga.Version)
		}
		shared := maps.Clone(beta.ValueType().(tftypes.Object).AttributeTypes)
		delete(shared, "betas")
		if betaType, gaType := (tftypes.Object{AttributeTypes: shared}), ga.ValueType(); !betaType.Equal(gaType) {
			t.Errorf("%s: the types differ in more than `betas`. Check that the move keeps every saved value.\nbeta %s\nGA   %s", name, betaType, gaType)
		}
	}
}

func TestFrom_refuses(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		from, to string
		version  int64
		state    string
		summary  string
	}{
		"another type":              {"anthropic_beta_rbac_group", "anthropic_skill", 0, `{"id": "rbac_group_1"}`, "Unable to Move Resource State"},
		"a later schema version":    {"anthropic_beta_skill", "anthropic_skill", 1, `{"id": "skill_1"}`, "Unable to Move Resource State"},
		"the way back to beta":      {"anthropic_skill", "anthropic_beta_skill", 0, `{"id": "skill_1"}`, "Unable to Move Resource State"},
		"state that does not parse": {"anthropic_beta_skill", "anthropic_skill", 0, `{"file": "x"}`, "Unable to move the saved state"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			resp := move(t, test.from, test.to, test.version, test.state, nil)

			if len(resp.Diagnostics) != 1 || resp.Diagnostics[0].Summary != test.summary {
				t.Errorf("got %v, want %q", resp.Diagnostics, test.summary)
			}
		})
	}
}

// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package betamove lets a `moved` block change a resource from its beta type to
// its GA type.
package betamove

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// From moves the state of betaType as it is, without the attributes that only
// betaType has. Terraform does not upgrade state before it moves it, so this is
// right only while both types are at schema version 0, which a test checks.
func From(betaType string) []resource.StateMover {
	return []resource.StateMover{{StateMover: func(ctx context.Context, req resource.MoveStateRequest, resp *resource.MoveStateResponse) {
		if req.SourceTypeName != betaType || req.SourceSchemaVersion != 0 {
			return
		}
		state, err := req.SourceRawState.UnmarshalWithOpts(resp.TargetState.Schema.Type().TerraformType(ctx),
			tfprotov6.UnmarshalOpts{ValueFromJSONOpts: tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true}})
		if err != nil {
			resp.Diagnostics.AddError("Unable to move the saved state", fmt.Sprintf("The state of this %s does not fit the new type: %s.\n\nTo continue, remove the resource from the state with `terraform state rm`, and import it at its new address.", betaType, err))
			return
		}
		resp.TargetState.Raw = state

		// Private state records where the resource lives and, for a skill, what was published.
		resp.TargetPrivate = req.SourcePrivate
	}}}
}

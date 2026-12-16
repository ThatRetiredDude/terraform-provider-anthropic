// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package telemetry_destination

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/choiceupgrade"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ resource.ResourceWithMoveState = (*TelemetryDestinationResource)(nil)

func (r *TelemetryDestinationResource) MoveState(context.Context) []resource.StateMover {
	return []resource.StateMover{{StateMover: moveFromBeta}}
}

func moveFromBeta(ctx context.Context, req resource.MoveStateRequest, resp *resource.MoveStateResponse) {
	if req.SourceTypeName != "anthropic_beta_telemetry_destination" {
		return
	}

	// Terraform does not upgrade state before it moves it. This upgrader reads
	// schema versions 0 and 1, and drops the attributes that only the beta type has.
	upgraded := resource.UpgradeStateResponse{State: resp.TargetState}
	choiceupgrade.FromStrings(req.SourceTypeName).StateUpgrader(ctx, resource.UpgradeStateRequest{RawState: req.SourceRawState}, &upgraded)
	resp.Diagnostics.Append(upgraded.Diagnostics...)
	resp.TargetState = upgraded.State

	// Private state records the platform and organization that own the destination.
	resp.TargetPrivate = req.SourcePrivate
}

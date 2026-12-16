// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package telemetry_destination

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ resource.ResourceWithUpgradeState = (*TelemetryDestinationResource)(nil)

func (r *TelemetryDestinationResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{}
}

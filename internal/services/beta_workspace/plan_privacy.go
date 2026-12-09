// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_workspace

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// planPrivacy plans inference_data_privacy as known after apply when state holds
// no value for it and an update changes `betas`. The API returns the value only
// with `efs-2026-10-01` in `anthropic-beta`, so that update can be the first to
// read it.
func planPrivacy(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || resp.Plan.Raw.IsNull() {
		return
	}
	var state, plan BetaWorkspaceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(resp.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !state.InferenceDataPrivacy.IsNull() || !plan.InferenceDataPrivacy.IsNull() || plan.Betas.Equal(state.Betas) {
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("inference_data_privacy"), customfield.UnknownObject[BetaWorkspaceInferenceDataPrivacyModel](ctx))...)
}

// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package skill

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/betamove"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ resource.ResourceWithMoveState = (*SkillResource)(nil)

func (r *SkillResource) MoveState(context.Context) []resource.StateMover {
	return betamove.From("anthropic_beta_skill")
}

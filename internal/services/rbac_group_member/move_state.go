// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package rbac_group_member

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/betamove"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var _ resource.ResourceWithMoveState = (*RBACGroupMemberResource)(nil)

func (r *RBACGroupMemberResource) MoveState(context.Context) []resource.StateMover {
	return betamove.From("anthropic_beta_rbac_group_member")
}

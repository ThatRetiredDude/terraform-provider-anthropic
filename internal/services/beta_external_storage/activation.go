// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_external_storage

import (
	"context"

	"github.com/anthropics/terraform-provider-anthropic/internal/apijson"
	"github.com/anthropics/terraform-provider-anthropic/internal/customfield"
)

// take records the storage as a request answered it, unless the request failed.
func (m *BetaExternalStorageModel) take(ctx context.Context, answer []byte, failed error) error {
	if failed != nil {
		return failed
	}
	// A status that is already known would keep its kind.
	m.Status = customfield.UnknownObject[BetaExternalStorageStatusModel](ctx)
	return apijson.UnmarshalComputed(answer, m)
}

// activated reports whether an activation has taken effect: the storage is then
// `available`, or `active` already.
func (m *BetaExternalStorageModel) activated(ctx context.Context) bool {
	status, _ := m.Status.Value(ctx)
	return status != nil && (status.Available != nil || status.Active != nil)
}

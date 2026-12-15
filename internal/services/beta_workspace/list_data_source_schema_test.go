// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_workspace_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_workspace"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaWorkspacesDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_workspace.BetaWorkspacesDataSourceModel)(nil)
	schema := beta_workspace.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}

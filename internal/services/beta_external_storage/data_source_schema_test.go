// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_external_storage_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/beta_external_storage"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestBetaExternalStorageDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*beta_external_storage.BetaExternalStorageDataSourceModel)(nil)
	schema := beta_external_storage.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}

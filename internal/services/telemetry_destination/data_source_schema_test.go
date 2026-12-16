// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package telemetry_destination_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/telemetry_destination"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestTelemetryDestinationDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*telemetry_destination.TelemetryDestinationDataSourceModel)(nil)
	schema := telemetry_destination.DataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}

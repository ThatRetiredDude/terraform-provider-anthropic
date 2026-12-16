// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package telemetry_destination_test

import (
	"context"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/services/telemetry_destination"
	"github.com/anthropics/terraform-provider-anthropic/internal/test_helpers"
)

func TestTelemetryDestinationsDataSourceModelSchemaParity(t *testing.T) {
	t.Parallel()
	nilModel := (*telemetry_destination.TelemetryDestinationsDataSourceModel)(nil)
	schema := telemetry_destination.ListDataSourceSchema(context.TODO())
	errs := test_helpers.ValidateDataSourceModelSchemaIntegrity(nilModel, schema)
	errs.Report(t)
}

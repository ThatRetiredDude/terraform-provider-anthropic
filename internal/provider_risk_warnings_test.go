// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

// Each warning goes by the attribute it points at.
const (
	complianceOff  = "state"
	enabledCleared = "settings"
	noBudget       = "schedule"
	contentFromAll = "traces"
	contentMoves   = "endpoint_url"
	wholeOrg       = "workspaces"
)

// attrs reads a few top-level attributes from JSON. The string "?" is a value
// that is not known yet, and so is each attribute that unknown names.
func (r oneResource) attrs(src string, unknown ...string) map[string]tftypes.Value {
	r.t.Helper()
	var given map[string]json.RawMessage
	if err := json.Unmarshal([]byte(src), &given); err != nil {
		r.t.Fatal(err)
	}
	whole, err := tftypes.Transform(fromJSON(r.t, r.typ, src), func(_ *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if v.Equal(tftypes.NewValue(tftypes.String, "?")) {
			return tftypes.NewValue(tftypes.String, tftypes.UnknownValue), nil
		}
		return v, nil
	})
	if err != nil {
		r.t.Fatal(err)
	}
	var all map[string]tftypes.Value
	if err := whole.As(&all); err != nil {
		r.t.Fatal(err)
	}
	out := map[string]tftypes.Value{}
	for name := range given {
		out[name] = all[name]
	}
	for _, name := range unknown {
		out[name] = tftypes.NewValue(all[name].Type(), tftypes.UnknownValue)
	}
	return out
}

// expectRisks fails unless a step raised no error, and a warning at exactly the
// wanted attributes.
func (r oneResource) expectRisks(step string, diags []*tfprotov6.Diagnostic, want ...string) {
	r.t.Helper()
	var got []string
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			r.t.Errorf("%s: error %q: %q", step, d.Summary, d.Detail)
		} else if steps := d.Attribute.Steps(); len(steps) > 0 {
			got = append(got, string(steps[0].(tftypes.AttributeName)))
		}
	}
	if !slices.Equal(got, want) {
		r.t.Errorf("%s: warnings at %q, want %q", step, got, want)
	}
}

// risk is one plan. An empty from is a create.
type risk struct {
	from, to string
	unknown  []string
	want     []string
}

func runRisks(t *testing.T, typeName, base string, risks map[string]risk) {
	t.Helper()
	for name, tc := range risks {
		t.Run(typeName+": "+name, func(t *testing.T) {
			r := newOneResource(t, typeName, base)
			to := r.attrs(tc.to, tc.unknown...)
			r.expectRisks("validate", r.validate(to))
			if tc.from == "" {
				r.expectRisks("create", r.create(to), tc.want...)
				return
			}
			from := r.attrs(tc.from)
			r.expectRisks("update", r.update(from, to), tc.want...)
			r.expectRisks("a plan that changes nothing", r.update(from, from))
			r.expectRisks("destroy", r.destroy(from))
			for step, diags := range r.unsent(from) {
				r.expectRisks(step, diags)
			}
		})
	}
}

func TestTurningTheComplianceAPIOffWarns(t *testing.T) {
	const on, off = `{"state": {"enabled": {}}}`, `{"state": {"disabled": {}}}`
	runRisks(t, "anthropic_compliance_settings", on, map[string]risk{
		"created off":   {to: off, want: []string{complianceOff}},
		"created on":    {to: on},
		"turned off":    {from: on, to: off, want: []string{complianceOff}},
		"turned on":     {from: off, to: on},
		"not known yet": {from: on, to: `{}`, unknown: []string{"state"}},
	})
}

func TestClearingClaudeTagsEnabledWarns(t *testing.T) {
	for typeName, base := range map[string]string{
		"anthropic_beta_claude_tag_slack_channel":   `{"slack": {"channel_id": "C0456EFGH", "workspace_id": "T0123ABCD"}, "settings": {}}`,
		"anthropic_beta_claude_tag_slack_workspace": `{"id": "id_1", "settings": {}}`,
	} {
		const on, off, unset = `{"settings": {"enabled": true}}`, `{"settings": {"enabled": false}}`, `{"settings": {}}`
		runRisks(t, typeName, base, map[string]risk{
			"false removed":           {from: off, to: unset, want: []string{enabledCleared}},
			"true removed":            {from: on, to: unset, want: []string{enabledCleared}},
			"changed":                 {from: off, to: on},
			"added":                   {from: unset, to: off},
			"another setting changes": {from: unset, to: `{"settings": {"instructions": "Keep replies short."}}`},
			"not known yet":           {from: off, to: `{}`, unknown: []string{"settings"}},
			// The create has a warning of its own about stored settings.
			"created without it": {to: unset},
		})
	}
}

func TestAScheduleWithoutABudgetWarns(t *testing.T) {
	const (
		daily  = `"schedule": {"cron": {"expression": "0 9 * * *", "timezone": "UTC"}}`
		hourly = `"schedule": {"cron": {"expression": "0 * * * *", "timezone": "UTC"}}`
		later  = `"schedule": {"cron": {"expression": "?", "timezone": "UTC"}}`
		capped = `"budget": {"limit": {"max_list_cost": {"amount": "2500", "currency": "USD"}}}`
	)
	of := func(parts ...string) string { return "{" + strings.Join(parts, ", ") + "}" }
	runRisks(t, "anthropic_beta_deployment", `{
		"name": "Daily order report",
		"agent": {"agent": {"id": "agent_011CZkYpogX7uDKUyvBTophP"}},
		"environment_id": "env_011CZkZ9X2dpNyB7HsEFoRfW",
		"initial_events": [{"user_message": {"content": [{"text": {"text": "Compile the report."}}]}}]
	}`, map[string]risk{
		"created with a schedule":      {to: of(daily), want: []string{noBudget}},
		"created with both":            {to: of(daily, capped)},
		"created with neither":         {to: of()},
		"schedule added":               {from: of(), to: of(daily), want: []string{noBudget}},
		"schedule changed":             {from: of(daily), to: of(hourly), want: []string{noBudget}},
		"expression not known yet":     {from: of(daily), to: of(later), want: []string{noBudget}},
		"budget removed":               {from: of(daily, capped), to: of(daily, `"budget": null`), want: []string{noBudget}},
		"schedule changed, capped":     {from: of(daily, capped), to: of(hourly, capped)},
		"budget added":                 {from: of(daily), to: of(daily, capped)},
		"budget not known yet":         {from: of(daily), to: of(hourly), unknown: []string{"budget"}},
		"schedule removed":             {from: of(daily), to: of(`"schedule": null`)},
		"budget removed, no schedule":  {from: of(capped), to: of(`"budget": null`)},
		"renamed, still with no limit": {from: of(daily), to: of(daily, `"name": "Order report"`)},
	})
}

// telemetryTypes are the destination types that this provider has.
func telemetryTypes(t *testing.T) []string {
	t.Helper()
	resp, err := providerserver.NewProtocol6(internal.NewProvider("test")())().GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for name := range resp.ResourceSchemas {
		if strings.HasSuffix(name, "_telemetry_destination") {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		t.Fatal("no telemetry destination type")
	}
	return names
}

const (
	allWorkspaces  = `{"all": {}}`
	oneWorkspace   = `{"include": {"workspace_ids": ["wrkspc_1"]}}`
	allButOne      = `{"exclude": {"workspace_ids": ["wrkspc_1"]}}`
	aDestination   = `{"endpoint_url": "https://a.example.com", "workspaces": {"all": {}}}`
	exportsContent = `{"content_mode": "content", "enabled": true}`
	exportsMeta    = `{"content_mode": "metadata_only", "enabled": true}`
)

func destination(endpoint, workspaces, traces string) string {
	return `{"endpoint_url": "` + endpoint + `", "workspaces": ` + workspaces + `, "traces": ` + traces + `}`
}

func TestExportingContentWidelyOrToAnotherHostWarns(t *testing.T) {
	const (
		a, b   = "https://a.example.com", "https://b.example.com"
		paused = `{"content_mode": "content", "enabled": false}`
	)
	wide, moves := []string{contentFromAll}, []string{contentMoves}
	for _, typeName := range telemetryTypes(t) {
		runRisks(t, typeName, aDestination, map[string]risk{
			"created with content, all":      {to: destination(a, allWorkspaces, `{"content_mode": "content"}`), want: wide},
			"created with CONTENT, all":      {to: destination(a, allWorkspaces, `{"content_mode": "CONTENT"}`), want: wide},
			"created with content, exclude":  {to: destination(a, allButOne, exportsContent), want: wide},
			"created with content, include":  {to: destination(a, oneWorkspace, exportsContent)},
			"created with traces off":        {to: destination(a, allWorkspaces, paused)},
			"created with metadata":          {to: destination(a, allWorkspaces, exportsMeta)},
			"created with the default":       {to: destination(a, allWorkspaces, "null")},
			"created, mode not known yet":    {to: destination(a, allWorkspaces, `{"content_mode": "?"}`)},
			"content turned on":              {from: destination(a, allWorkspaces, exportsMeta), to: destination(a, allWorkspaces, exportsContent), want: wide},
			"traces turned on":               {from: destination(a, allWorkspaces, paused), to: destination(a, allWorkspaces, exportsContent), want: wide},
			"include to all":                 {from: destination(a, oneWorkspace, exportsContent), to: destination(a, allWorkspaces, exportsContent), want: wide},
			"an exclusion removed":           {from: destination(a, allButOne, exportsContent), to: destination(a, `{"exclude": {}}`, exportsContent), want: wide},
			"exclude to all":                 {from: destination(a, allButOne, exportsContent), to: destination(a, allWorkspaces, exportsContent), want: wide},
			"all to exclude":                 {from: destination(a, allWorkspaces, exportsContent), to: destination(a, allButOne, exportsContent)},
			"an exclusion added":             {from: destination(a, allButOne, exportsContent), to: destination(a, `{"exclude": {"workspace_ids": ["wrkspc_1", "wrkspc_2"]}}`, exportsContent)},
			"a content limit added":          {from: destination(a, allWorkspaces, exportsContent), to: destination(a, allWorkspaces, `{"content_mode": "content", "enabled": true, "max_content_bytes": 100}`)},
			"content turned off":             {from: destination(a, allWorkspaces, exportsContent), to: destination(a, allWorkspaces, exportsMeta)},
			"traces turned off":              {from: destination(a, allWorkspaces, exportsContent), to: destination(a, allWorkspaces, paused)},
			"all to include":                 {from: destination(a, allWorkspaces, exportsContent), to: destination(a, oneWorkspace, exportsContent)},
			"renamed":                        {from: destination(a, allWorkspaces, exportsContent), to: `{"display_name": "Traces", "traces": ` + exportsContent + `}`},
			"another host":                   {from: destination(a, oneWorkspace, exportsContent), to: destination(b, oneWorkspace, exportsContent), want: moves},
			"another host, traces off":       {from: destination(a, oneWorkspace, paused), to: destination(b, oneWorkspace, paused), want: moves},
			"another host, all":              {from: destination(a, allWorkspaces, exportsContent), to: destination(b, allWorkspaces, exportsContent), want: moves},
			"another host, content turns on": {from: destination(a, allWorkspaces, exportsMeta), to: destination(b, allWorkspaces, exportsContent), want: []string{contentFromAll, contentMoves}},
			"another host, metadata":         {from: destination(a, allWorkspaces, exportsMeta), to: destination(b, allWorkspaces, exportsMeta)},
			"another path, case and port":    {from: destination(a, oneWorkspace, exportsContent), to: destination("https://A.example.com:443/otlp", oneWorkspace, exportsContent)},
			"another host, mode not known":   {from: destination(a, oneWorkspace, exportsContent), to: destination(b, oneWorkspace, `{"content_mode": "?"}`), want: moves},
			"to all, mode not known":         {from: destination(a, oneWorkspace, exportsContent), to: destination(a, allWorkspaces, `{"content_mode": "?"}`), want: wide},
			"another host, traces not known": {from: destination(a, oneWorkspace, exportsContent), to: destination(b, oneWorkspace, "null"), unknown: []string{"traces"}, want: moves},
			"metadata, mode not known":       {from: destination(a, oneWorkspace, exportsMeta), to: destination(b, allWorkspaces, `{"content_mode": "?"}`)},
			"a host not known yet":           {from: destination(a, oneWorkspace, exportsContent), to: destination("?", oneWorkspace, exportsContent), want: moves},
		})
	}
}

func TestADestinationOnAWSWarnsThatItCoversTheOrganization(t *testing.T) {
	const endpoint = "https://a.example.com"
	for _, typeName := range telemetryTypes(t) {
		for name, tc := range map[string]risk{
			"created with all":     {to: allWorkspaces, want: []string{wholeOrg}},
			"created with exclude": {to: allButOne, want: []string{wholeOrg}},
			"created with include": {to: oneWorkspace},
			"include to all":       {from: oneWorkspace, to: allWorkspaces, want: []string{wholeOrg}},
			"exclude to all":       {from: allButOne, to: allWorkspaces, want: []string{wholeOrg}},
			"empty exclude to all": {from: `{"exclude": {}}`, to: allWorkspaces, want: []string{wholeOrg}},
			"all to exclude":       {from: allWorkspaces, to: allButOne},
			"all to include":       {from: allWorkspaces, to: oneWorkspace},
			"still all":            {from: allWorkspaces, to: allWorkspaces},
		} {
			t.Run(typeName+": "+name, func(t *testing.T) {
				ctx := context.Background()
				isolateEnv(t)
				newGateway(t)
				r := newOneResource(t, typeName, aDestination)
				r.srv = providerserver.NewProtocol6(internal.NewProviderWithGatewayTransport("test", stubRoutes))()
				block := map[string]tftypes.Value{}
				for name, v := range map[string]string{"platform": "aws", "aws_region": "us-east-1", "aws_account_id": "unchecked", "workspace_id": testWorkspace, "api_key": "gateway-key"} {
					block[name] = tftypes.NewValue(tftypes.String, v)
				}
				configured, err := r.srv.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{Config: with(t, internal.ProviderSchema(ctx).Type().TerraformType(ctx), nil, block)})
				if err != nil || len(protoErrors(configured.Diagnostics)) != 0 {
					t.Fatalf("configure: %v %v", err, protoErrors(configured.Diagnostics))
				}
				to := r.attrs(`{"display_name": "Traces", "workspaces": ` + tc.to + `}`)
				if tc.from == "" {
					r.expectRisks("create", r.create(to), tc.want...)
					return
				}
				prior := r.state(r.attrs(destination(endpoint, tc.from, exportsMeta)))
				planned, err := r.srv.PlanResourceChange(ctx, &tfprotov6.PlanResourceChangeRequest{
					TypeName: typeName, PriorState: prior, ProposedNewState: with(t, r.typ, prior, to), Config: with(t, r.typ, r.base, to),
					PriorPrivate: r.planFrom(null(t, r.typ), r.base, r.base).PlannedPrivate,
				})
				if err != nil {
					t.Fatal(err)
				}
				r.expectRisks("update", planned.Diagnostics, tc.want...)
			})
		}
	}
}

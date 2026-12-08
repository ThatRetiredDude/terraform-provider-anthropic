// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_spend_limit_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// A replacement deletes the old limit first, so a value that the API refuses has
// to fail before the apply. It must pass validation, which a destroy also runs.
func TestAValueTheAPIRefusesFailsThePlan(t *testing.T) {
	for _, tc := range []struct {
		amount, period string
		valid          bool
		says           string // part of the error, or the whole warning
	}{
		{`"50000"`, `"monthly"`, true, ""},
		{`"50000"`, `null`, true, ""},
		{`"0"`, `"daily"`, true, ""},
		{`"9223372036854775807"`, `"weekly"`, true, ""},
		// Leading zeros apply, so they must not fail the plan.
		{`"050000"`, `"monthly"`, true, `Amount has leading zeros: The API stores "050000" as "50000", so every plan will show a change. Write "50000".`},
		{`"00"`, `"monthly"`, true, `Amount has leading zeros: The API stores "00" as "0", so every plan will show a change. Write "0".`},
		{`"50000"`, `"Monthly"`, false, `"monthly"`},
		{`"50000"`, `"wee\u212aly"`, false, `"weekly"`}, // a Kelvin sign
		{`"500.00"`, `"monthly"`, false, ""},
		{`"-1"`, `"monthly"`, false, ""},
		{`""`, `"monthly"`, false, ""},
		{`"50000\n"`, `"monthly"`, false, ""},
		{`"10000000000000000000"`, `"monthly"`, false, "19 digits"},
		{`"00000000000000050000"`, `"monthly"`, false, "19 digits"},
	} {
		t.Run(tc.amount+" "+tc.period, func(t *testing.T) {
			p := newPlanner(t)
			config := p.object(fmt.Sprintf(`{"amount": %s, "period": %s, "scope": {"organization": {}}}`, tc.amount, tc.period))
			validated, err := p.server.ValidateResourceConfig(context.Background(), &tfprotov6.ValidateResourceConfigRequest{TypeName: typeName, Config: p.dynamic(config)})
			if err != nil {
				t.Fatal(err)
			}
			p.failOn("validate", validated.Diagnostics)

			none := tftypes.NewValue(p.typ, nil)
			state := p.object(`{"id": "spl_1", "amount": "1", "period": "monthly", "scope": {"organization": {}}}`)
			for _, plan := range []struct {
				name                    string
				prior, proposed, config tftypes.Value
				valid                   bool
				says                    string
			}{
				{"create", none, config, config, tc.valid, tc.says},
				{"change", state, p.proposedNew(state, config), config, tc.valid, tc.says},
				{"destroy", p.proposedNew(state, config), none, none, true, ""},
			} {
				resp, err := p.server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{TypeName: typeName, PriorState: p.dynamic(plan.prior), ProposedNewState: p.dynamic(plan.proposed), Config: p.dynamic(plan.config)})
				if err != nil {
					t.Fatal(err)
				}
				var errs, warnings []string
				for _, d := range resp.Diagnostics {
					if d.Severity == tfprotov6.DiagnosticSeverityError {
						errs = append(errs, d.Summary+": "+d.Detail)
					} else {
						warnings = append(warnings, d.Summary+": "+d.Detail)
					}
				}
				if valid := len(errs) == 0; valid != plan.valid {
					t.Errorf("%s: valid = %t, want %t: %q", plan.name, valid, plan.valid, errs)
				}
				if !plan.valid && !slices.ContainsFunc(errs, func(text string) bool { return strings.Contains(text, plan.says) }) {
					t.Errorf("%s: no error says %s", plan.name, plan.says)
				}
				var want []string
				if plan.valid && plan.says != "" {
					want = []string{plan.says}
				}
				if !slices.Equal(warnings, want) {
					t.Errorf("%s: warnings = %q, want %q", plan.name, warnings, want)
				}
			}
		})
	}
}

// A value from another resource may not be known until the apply.
func TestAnUnknownValuePassesThePlan(t *testing.T) {
	p := newPlanner(t)
	var attrs map[string]tftypes.Value
	if err := p.object(`{"scope": {"organization": {}}}`).As(&attrs); err != nil {
		t.Fatal(err)
	}
	attrs["amount"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	attrs["period"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	config := tftypes.NewValue(p.typ, attrs)
	state := p.object(`{"id": "spl_1", "amount": "1", "period": "monthly", "scope": {"organization": {}}}`)
	for _, plan := range []struct {
		name            string
		prior, proposed tftypes.Value
	}{
		{"create", tftypes.NewValue(p.typ, nil), config},
		{"change", state, p.proposedNew(state, config)},
	} {
		resp, err := p.server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{TypeName: typeName, PriorState: p.dynamic(plan.prior), ProposedNewState: p.dynamic(plan.proposed), Config: p.dynamic(config)})
		if err != nil {
			t.Fatal(err)
		}
		p.failOn(plan.name, resp.Diagnostics)
	}
}

// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/anthropics/terraform-provider-anthropic/internal"
)

// oneResource is a resource whose configuration is base, as JSON, with a few
// attributes on top.
type oneResource struct {
	t        *testing.T
	srv      tfprotov6.ProviderServer
	typeName string
	typ      tftypes.Type
	base     *tfprotov6.DynamicValue
}

func newOneResource(t *testing.T, typeName, base string) oneResource {
	t.Helper()
	srv := providerserver.NewProtocol6(internal.NewProvider("test")())()
	typ := resourceType(t, srv, typeName)
	return oneResource{t, srv, typeName, typ, encode(t, typ, fromJSON(t, typ, base))}
}

// expect fails unless a step raised no error, as before these warnings existed,
// and exactly the wanted warnings under one root attribute.
func (r oneResource) expect(step, root string, diags []*tfprotov6.Diagnostic, want ...string) {
	r.t.Helper()
	var warnings []string
	for _, d := range diags {
		said := d.Attribute.String() + ": " + d.Summary + ": " + d.Detail
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			r.t.Errorf("%s: error %q", step, said)
		} else if strings.HasPrefix(said, `AttributeName("`+root+`")`) {
			warnings = append(warnings, said)
		}
	}
	if !slices.Equal(warnings, want) {
		r.t.Errorf("%s: warnings = %q, want %q", step, warnings, want)
	}
}

func (r oneResource) has(attribute string) bool {
	_, ok := r.typ.(tftypes.Object).AttributeTypes[attribute]
	return ok
}

// validate is what `terraform validate` reports.
func (r oneResource) validate(attrs map[string]tftypes.Value) []*tfprotov6.Diagnostic {
	r.t.Helper()
	resp, err := r.srv.ValidateResourceConfig(context.Background(), &tfprotov6.ValidateResourceConfigRequest{
		TypeName: r.typeName, Config: with(r.t, r.typ, r.base, attrs),
		ClientCapabilities: &tfprotov6.ValidateResourceConfigClientCapabilities{WriteOnlyAttributesAllowed: true},
	})
	if err != nil {
		r.t.Fatal(err)
	}
	return resp.Diagnostics
}

func (r oneResource) planFrom(prior, proposed, config *tfprotov6.DynamicValue) *tfprotov6.PlanResourceChangeResponse {
	r.t.Helper()
	resp, err := r.srv.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName: r.typeName, PriorState: prior, ProposedNewState: proposed, Config: config,
	})
	if err != nil {
		r.t.Fatal(err)
	}
	return resp
}

// state is what an apply of base leaves, with attrs on top: the schema's defaults
// are filled in, and what only the API knows is null.
func (r oneResource) state(attrs map[string]tftypes.Value) *tfprotov6.DynamicValue {
	r.t.Helper()
	created := r.planFrom(null(r.t, r.typ), r.base, r.base)
	r.expect("base", "", created.Diagnostics)
	known, err := tftypes.Transform(decode(r.t, r.typ, created.PlannedState), func(_ *tftypes.AttributePath, v tftypes.Value) (tftypes.Value, error) {
		if !v.IsKnown() {
			return tftypes.NewValue(v.Type(), nil), nil
		}
		return v, nil
	})
	if err != nil {
		r.t.Fatal(err)
	}
	state := encode(r.t, r.typ, known)
	if r.has("id") {
		state = with(r.t, r.typ, state, map[string]tftypes.Value{"id": tftypes.NewValue(tftypes.String, "id_1")})
	}
	return with(r.t, r.typ, state, attrs)
}

// create, update and destroy are what `terraform plan` reports for each.
func (r oneResource) create(attrs map[string]tftypes.Value) []*tfprotov6.Diagnostic {
	r.t.Helper()
	config := with(r.t, r.typ, r.base, attrs)
	return r.planFrom(null(r.t, r.typ), config, config).Diagnostics
}

func (r oneResource) update(from, to map[string]tftypes.Value) []*tfprotov6.Diagnostic {
	r.t.Helper()
	prior := r.state(from)
	return r.planFrom(prior, with(r.t, r.typ, prior, to), with(r.t, r.typ, r.base, to)).Diagnostics
}

func (r oneResource) destroy(from map[string]tftypes.Value) []*tfprotov6.Diagnostic {
	r.t.Helper()
	prior := r.state(from)
	if r.has("deletion_protection") {
		prior = with(r.t, r.typ, prior, map[string]tftypes.Value{"deletion_protection": tftypes.NewValue(tftypes.Bool, false)})
	}
	return r.planFrom(prior, null(r.t, r.typ), null(r.t, r.typ)).Diagnostics
}

// unsent is what `terraform plan` reports for each change that sends no request
// body: state and block both hold attrs, and one such attribute changes.
func (r oneResource) unsent(attrs map[string]tftypes.Value) map[string][]*tfprotov6.Diagnostic {
	r.t.Helper()
	out := map[string][]*tfprotov6.Diagnostic{}
	for name, value := range map[string]tftypes.Value{
		"deletion_protection": tftypes.NewValue(tftypes.Bool, false),
		"betas":               tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "example-2026-01-01")}),
	} {
		if r.has(name) {
			to := maps.Clone(attrs)
			to[name] = value
			out["only "+name+" changes"] = r.update(attrs, to)
		}
	}
	return out
}

// The API refuses a null value on create. On update it takes one as "remove this
// key", so the key is never stored and every later plan adds it again. Both plans
// go on as before, with a warning. Nothing else sends the map, so nothing else warns.
func TestANullValueInMetadataOrTagsWarnsOnACreateOrAnUpdate(t *testing.T) {
	const warning = `AttributeName("%[1]s"): Null value in %[1]s: At least one key in %[1]s has a null value. On create the API refuses a null value, so the apply fails. On update the API removes the key, and every later plan shows it as a change. Leave such a key out instead.`
	var (
		text     = func(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }
		unset    = tftypes.NewValue(tftypes.String, nil)
		notKnown = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
		mapType  = tftypes.Map{ElementType: tftypes.String}
	)
	for typeName, resource := range map[string]struct{ attribute, base string }{
		bedrockAgent:                  {"metadata", bedrockBare},
		bedrockStore:                  {"metadata", `{"name": "Preferences"}`},
		"anthropic_beta_agent":        {"metadata", `{"name": "My First Agent", "model": {"id": "claude-opus-5-5"}}`},
		"anthropic_beta_environment":  {"metadata", `{"name": "python-data-analysis"}`},
		"anthropic_beta_memory_store": {"metadata", `{"name": "team-runbooks"}`},
		"anthropic_beta_vault":        {"metadata", `{"display_name": "Example vault"}`},
		"anthropic_workspace":         {"tags", `{"name": "Workspace Name"}`},
		"anthropic_beta_workspace":    {"tags", `{"name": "Workspace Name"}`},
		"anthropic_beta_vault_credential": {"metadata", `{
			"vault_id": "vlt_011CZkZDLs7fYzm1hXNPeRjv",
			"auth": {"static_bearer": {"token_wo": "bearer_exampletoken", "token_wo_version": 1, "mcp_server_url": "https://example.com/sse"}}
		}`},
		"anthropic_beta_deployment": {"metadata", `{
			"name": "Daily order report",
			"agent": {"agent": {"id": "agent_011CZkYpogX7uDKUyvBTophP"}},
			"environment_id": "env_011CZkZ9X2dpNyB7HsEFoRfW",
			"initial_events": [{"user_message": {"content": [{"text": {"text": "Compile the report."}}]}}]
		}`},
	} {
		holding := func(values any) map[string]tftypes.Value {
			return map[string]tftypes.Value{resource.attribute: tftypes.NewValue(mapType, values)}
		}
		stored := holding(map[string]tftypes.Value{"team": text("a"), "env": text("prod")})
		for name, tc := range map[string]struct {
			values any
			warns  bool
		}{
			"a null value":                    {map[string]tftypes.Value{"team": unset, "env": text("prod")}, true},
			"only null values":                {map[string]tftypes.Value{"team": unset, "env": unset}, true},
			"a null value, one not known yet": {map[string]tftypes.Value{"team": unset, "env": notKnown}, true},
			"values":                          {values: map[string]tftypes.Value{"team": text("b"), "env": text("prod")}},
			"an empty value":                  {values: map[string]tftypes.Value{"team": text("")}},
			"a value not known yet":           {values: map[string]tftypes.Value{"team": notKnown, "env": text("prod")}},
			"an empty map":                    {values: map[string]tftypes.Value{}},
			"no map":                          {values: nil},
			"a map not known yet":             {values: tftypes.UnknownValue},
		} {
			t.Run(typeName+": "+name, func(t *testing.T) {
				r := newOneResource(t, typeName, resource.base)
				var want []string
				if tc.warns {
					want = []string{fmt.Sprintf(warning, resource.attribute)}
				}
				r.expect("create", resource.attribute, r.create(holding(tc.values)), want...)
				r.expect("update", resource.attribute, r.update(stored, holding(tc.values)), want...)
				r.expect("validate", resource.attribute, r.validate(holding(tc.values)))
				if tftypes.NewValue(mapType, tc.values).IsFullyKnown() {
					r.expect("a plan that changes nothing", resource.attribute, r.update(holding(tc.values), holding(tc.values)))
					r.expect("destroy", resource.attribute, r.destroy(holding(tc.values)))
					for step, diags := range r.unsent(holding(tc.values)) {
						r.expect(step, resource.attribute, diags)
					}
				}
			})
		}
	}
}

// Only an update sends the precondition, and the API refuses one whose hash is
// missing or malformed. That plan goes on as before, with a warning. Nothing
// else warns.
func TestAMemorysPreconditionWithoutAWellFormedHashWarnsOnAnUpdate(t *testing.T) {
	const (
		hash      = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
		fix       = "Set it to the stored memory's content_sha256, or remove precondition."
		missing   = `AttributeName("precondition").AttributeName("content_sha256"): No hash in precondition: The precondition has no content_sha256, and the API refuses an update without one (64 lowercase hexadecimal characters). ` + fix
		malformed = `AttributeName("precondition").AttributeName("content_sha256").AttributeName("content_sha256"): Malformed hash in precondition: The precondition's content_sha256 is not 64 lowercase hexadecimal characters, and the API refuses an update unless it is. ` + fix
	)
	var (
		text      = func(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }
		kind      = tftypes.Object{AttributeTypes: map[string]tftypes.Type{"content_sha256": tftypes.String}}
		condition = tftypes.Object{AttributeTypes: map[string]tftypes.Type{"content_sha256": kind}}
		kindOf    = func(kindValue any) tftypes.Value {
			return tftypes.NewValue(condition, map[string]tftypes.Value{"content_sha256": tftypes.NewValue(kind, kindValue)})
		}
		hashOf = func(hashValue any) tftypes.Value {
			return kindOf(map[string]tftypes.Value{"content_sha256": tftypes.NewValue(tftypes.String, hashValue)})
		}
	)
	type row struct {
		precondition tftypes.Value
		want         []string
	}
	bad := func(value string) row { return row{hashOf(value), []string{malformed}} }
	for name, tc := range map[string]row{
		"no hash":                      {hashOf(nil), []string{missing}},
		"an empty hash":                bad(""),
		"a short hash":                 bad("ABCDEF"),
		"upper case":                   bad(strings.ToUpper(hash)),
		"one character short":          bad(hash[1:]),
		"one character long":           bad(hash + "0"),
		"not hexadecimal":              bad("g" + hash[1:]),
		"a trailing line break":        bad(hash + "\n"),
		"a prefix":                     bad("sha256:" + hash),
		"a hash":                       {hashOf(hash), nil},
		"a hash not known yet":         {hashOf(tftypes.UnknownValue), nil},
		"a kind not known yet":         {kindOf(tftypes.UnknownValue), nil},
		"a precondition not known yet": {tftypes.NewValue(condition, tftypes.UnknownValue), nil},
		"no precondition":              {tftypes.NewValue(condition, nil), nil},
	} {
		for _, typeName := range []string{bedrockMemory, "anthropic_beta_memory"} {
			t.Run(typeName+": "+name, func(t *testing.T) {
				r := newOneResource(t, typeName, `{"memory_store_id": "memstore_1", "path": "/a", "content": "v1"}`)
				given := map[string]tftypes.Value{"precondition": tc.precondition}
				and := func(name, value string) map[string]tftypes.Value {
					return map[string]tftypes.Value{"precondition": tc.precondition, name: text(value)}
				}
				r.expect("new content", "precondition", r.update(nil, and("content", "v2")), tc.want...)
				r.expect("a precondition alone", "precondition", r.update(nil, given), tc.want...)
				r.expect("validate", "precondition", r.validate(given))
				r.expect("create", "precondition", r.create(given))
				r.expect("a replacement", "precondition", r.update(nil, and("memory_store_id", "memstore_2")))
				if tc.precondition.IsFullyKnown() {
					r.expect("a plan that changes nothing", "precondition", r.update(given, given))
					r.expect("destroy", "precondition", r.destroy(given))
					for step, diags := range r.unsent(given) {
						r.expect(step, "precondition", diags)
					}
				}
			})
		}
	}
}

// Terraform prints a provider's message as it is, and a provider cannot tell what
// the configuration marks as sensitive. So a warning says what is wrong and
// where, in words of its own.
func TestAWarningQuotesNothingFromTheConfiguration(t *testing.T) {
	const written = "customer_acme"
	vault := newOneResource(t, "anthropic_beta_vault", `{"display_name": "Example vault", "metadata": {"`+written+`": null}}`)
	memory := newOneResource(t, "anthropic_beta_memory", `{
		"memory_store_id": "memstore_1", "path": "/a", "content": "v1",
		"precondition": {"content_sha256": {"content_sha256": "`+written+`"}}
	}`)
	for name, diags := range map[string][]*tfprotov6.Diagnostic{
		"a key with a null value": vault.create(nil),
		"a malformed hash":        memory.update(nil, map[string]tftypes.Value{"content": tftypes.NewValue(tftypes.String, "v2")}),
	} {
		if len(diags) != 1 {
			t.Errorf("%s: %d messages, want 1", name, len(diags))
		}
		for _, d := range diags {
			if strings.Contains(d.Summary+d.Detail, written) {
				t.Errorf("%s: %q: %q quotes %q", name, d.Summary, d.Detail, written)
			}
		}
	}
}

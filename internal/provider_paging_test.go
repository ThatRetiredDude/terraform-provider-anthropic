// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package internal_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// pagedAPI is the real provider, configured for an API that answers every list
// in three pages: one object, then no objects but word that more follow, then
// one last object.
func pagedAPI(t *testing.T, first, last string) tfprotov6.ProviderServer {
	t.Helper()
	isolateEnv(t)
	pages := map[string]string{
		"":        `{"data":[{"id":"` + first + `"}],"has_more":true,"first_id":"` + first + `","last_id":"` + first + `"}`,
		first:     `{"data":[],"has_more":true,"first_id":null,"last_id":"skipped"}`,
		"skipped": `{"data":[{"id":"` + last + `"}],"has_more":false,"first_id":"` + last + `","last_id":"` + last + `"}`,
	}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		w.Header().Set("anthropic-organization-id", testOrg)
		if r.URL.Path == "/v1/organizations/me" {
			_, _ = w.Write([]byte(`{"id":"` + testOrg + `","type":"organization"}`))
			return
		}
		_, _ = w.Write([]byte(pages[r.URL.Query().Get("after_id")]))
	}))
	t.Cleanup(api.Close)
	return (&workspaceAPI{Server: api}).block(t, "sk-ant-admin01-test", "")
}

// A page with no objects doesn't end a list while the API says that more follow,
// so items holds the objects on both sides of it.
func TestAListReadsPastAnEmptyPage(t *testing.T) {
	srv := pagedAPI(t, "wrkspc_01", "wrkspc_03")
	var items []tftypes.Value
	if err := readTimes(t, srv, "anthropic_workspaces", nil)["items"].As(&items); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, item := range items {
		attrs := map[string]tftypes.Value{}
		if err := item.As(&attrs); err != nil {
			t.Fatal(err)
		}
		got = append(got, text(t, attrs["id"]))
	}
	if want := []string{"wrkspc_01", "wrkspc_03"}; !slices.Equal(got, want) {
		t.Errorf("items holds %v, want %v", got, want)
	}
}

// A lookup by filters counts the matches on both sides of the empty page too, so
// it reports two matches instead of settling on the first.
func TestALookupCountsMatchesPastAnEmptyPage(t *testing.T) {
	srv := pagedAPI(t, "user_01", "user_03")
	ctx := context.Background()
	schemas, err := srv.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	typ := schemas.DataSourceSchemas["anthropic_organization_user"].ValueType()
	filters := typ.(tftypes.Object).AttributeTypes["find_one_by"]
	config := with(t, typ, nil, map[string]tftypes.Value{"find_one_by": tftypes.NewValue(filters, map[string]tftypes.Value{
		"email": tftypes.NewValue(tftypes.String, nil),
		"roles": tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{tftypes.NewValue(tftypes.String, "admin")}),
	})})
	resp, err := srv.ReadDataSource(ctx, &tfprotov6.ReadDataSourceRequest{TypeName: "anthropic_organization_user", Config: config})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := protoErrors(resp.Diagnostics), []string{"More than one match for find_one_by"}; !slices.Equal(got, want) {
		t.Errorf("the lookup reported %v, want %v", got, want)
	}
}

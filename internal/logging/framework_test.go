// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package logging

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tfsdklogtest"
)

func TestCapFrameworkLevel(t *testing.T) {
	for _, tc := range []struct{ framework, sdk, want string }{
		{"", "", "DEBUG"},
		{"", "trace", "DEBUG"},
		{"TRACE", "", "DEBUG"},
		{" trace ", "OFF", "DEBUG"},
		{"JSON", "verbose", "DEBUG"}, // the framework ignores both and logs at TRACE
		// Never made noisier.
		{"", "DEBUG", ""},
		{"", " off ", ""},
		{"JSON", "WARN", "JSON"},
		{"debug", "", "debug"},
		{"INFO", "", "INFO"},
		{"WARN", "", "WARN"},
		{"ERROR", "", "ERROR"},
		{"OFF", "TRACE", "OFF"},
	} {
		t.Setenv(frameworkLevelEnv, tc.framework)
		t.Setenv(sdkLevelEnv, tc.sdk)
		if err := CapFrameworkLevel(); err != nil {
			t.Fatal(err)
		}
		if got := os.Getenv(frameworkLevelEnv); got != tc.want {
			t.Errorf("framework %q, sdk %q: got %q, want %q", tc.framework, tc.sdk, got, tc.want)
		}
	}
}

func TestCapFrameworkLevelKeepsSensitiveValuesOutOfLogs(t *testing.T) {
	const secret = "hunter2"
	for _, level := range []string{"", "TRACE"} {
		t.Setenv(frameworkLevelEnv, level)
		t.Setenv(sdkLevelEnv, "")

		if !strings.Contains(frameworkLogs(t, secret), secret) {
			t.Fatal("the framework no longer logs sensitive values at TRACE, so the cap may not be needed")
		}
		if err := CapFrameworkLevel(); err != nil {
			t.Fatal(err)
		}
		logs := frameworkLogs(t, secret)
		if strings.Contains(logs, secret) {
			t.Errorf("%s=%q: sensitive value logged:\n%s", frameworkLevelEnv, level, logs)
		}
		if !strings.Contains(logs, `"@level":"debug"`) {
			t.Errorf("%s=%q: debug lines missing:\n%s", frameworkLevelEnv, level, logs)
		}
	}
}

// frameworkLogs reads a resource whose sensitive attribute holds secret, and
// returns what the framework logged.
func frameworkLogs(t *testing.T, secret string) string {
	t.Helper()

	var logs bytes.Buffer
	ctx := tfsdklogtest.RootLogger(context.Background(), &logs)

	objectType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{"secret": tftypes.String}}
	state, err := tfprotov6.NewDynamicValue(objectType, tftypes.NewValue(objectType, map[string]tftypes.Value{
		"secret": tftypes.NewValue(tftypes.String, `"`+secret+`"`),
	}))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := providerserver.NewProtocol6(secretProvider{})().ReadResource(ctx, &tfprotov6.ReadResourceRequest{
		TypeName:     "test_secret",
		CurrentState: &state,
	})
	if err != nil || len(resp.Diagnostics) > 0 {
		t.Fatalf("ReadResource: %v %v", err, resp.Diagnostics)
	}
	return logs.String()
}

type secretProvider struct{ provider.Provider }

func (secretProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "test"
}

func (secretProvider) DataSources(context.Context) []func() datasource.DataSource { return nil }

func (secretProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{func() resource.Resource { return secretResource{} }}
}

type secretResource struct{ resource.Resource }

func (secretResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "test_secret"
}

func (secretResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"secret": schema.StringAttribute{Required: true, Sensitive: true, CustomType: jsontypes.NormalizedType{}},
	}}
}

func (secretResource) Read(context.Context, resource.ReadRequest, *resource.ReadResponse) {}

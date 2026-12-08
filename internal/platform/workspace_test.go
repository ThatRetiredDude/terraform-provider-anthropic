// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform_test

import (
	"net/http"
	"testing"

	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
)

func TestSendWorkspaceGoesByThePath(t *testing.T) {
	const header, block = "Anthropic-Workspace-Id", "wrkspc_01a"
	for path, want := range map[string]string{
		"/v1/models":                                 block,
		"/v1/vaults/vlt_1":                           block,
		"/v1/skills/skill_1/versions":                block,
		"/proxy/anthropic/v1/agents":                 block,
		"/v1/organizations_export":                   block,
		"/v1/organizations":                          "",
		"/v1/organizations/me":                       "",
		"/v1/organizations/workspaces/wrkspc_01a":    "",
		"/proxy/anthropic/v1/organizations/api_keys": "",
	} {
		var sent string
		transport := platform.SendWorkspace(roundTrip(func(r *http.Request) (*http.Response, error) {
			sent = r.Header.Get(header)
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		}), block)
		req, err := http.NewRequest(http.MethodGet, "https://api.example.test"+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := transport.RoundTrip(req); err != nil {
			t.Fatal(err)
		}
		if sent != want {
			t.Errorf("%s: sent %q, want %q", path, sent, want)
		}
		if got := req.Header.Get(header); got != "" {
			t.Errorf("%s: the caller's request now names %q", path, got)
		}
	}
}

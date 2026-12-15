// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform

import "net/http"

// SendWorkspace wraps the transport of a client that authenticates with an API
// key that isn't scoped to a workspace, to name the block's workspace_id on each
// workspace-level request. Such a key acts in the workspace a request names, and
// is refused when the request names none. The Admin API refuses it when a
// request does name one, so requests to it go without. The rule goes by path so
// that it covers every resource type. Like NoteAnswers, it must stay a transport.
func SendWorkspace(base http.RoundTripper, workspaceID string) http.RoundTripper {
	return workspaceSender{base, workspaceID}
}

type workspaceSender struct {
	base        http.RoundTripper
	workspaceID string
}

func (t workspaceSender) RoundTrip(req *http.Request) (*http.Response, error) {
	if organizationLevelPath(req.URL.Path) {
		return t.base.RoundTrip(req)
	}
	// RoundTrippers must not mutate the caller's request.
	clone := req.Clone(req.Context())
	clone.Header.Set(workspaceHeader, t.workspaceID)
	return t.base.RoundTrip(clone)
}

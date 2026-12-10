// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package platform

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/anthropics/anthropic-sdk-go/v2/config"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// lastAnswer is how the API answered the latest request of one create, read,
// update, delete or import. Only the latest counts: an earlier refusal that the
// resource got past is not why it failed.
type lastAnswer struct {
	mu sync.Mutex
	// status is 0 when the latest request got no response, or none was sent.
	status            int
	organizationLevel bool
	// unnamed says that status is a 404 without the anthropic-organization-id header.
	unnamed bool
}

// refusesWith404 are the types that can answer 404, not 403, to a credential or
// an organization that may not use them. A real "not found" has the
// anthropic-organization-id header, so a 404 without it is such a refusal.
var refusesWith404 = map[string]bool{
	"anthropic_beta_external_storage":     true,
	"anthropic_beta_organization_webhook": true,
	"anthropic_service_account":           true,
	"anthropic_workspace_service_account": true,
	federationIssuer:                      true,
	federationRule:                        true,
	ruleWorkspace:                         true,
}

// NeedAnOrgAdminProfile names the organization-level types that refuse an API key.
const NeedAnOrgAdminProfile = "Service accounts, federation, and changes to telemetry destinations need a profile with the `org:admin` scope: `ant auth login --scope org:admin`, or a federation profile in CI."

type lastAnswerKey struct{}

// watchAnswers returns the context to make requests with and the record of their
// latest answer, which every watcher of one operation shares.
func watchAnswers(ctx context.Context) (context.Context, *lastAnswer) {
	if last, ok := ctx.Value(lastAnswerKey{}).(*lastAnswer); ok {
		return ctx, last
	}
	last := &lastAnswer{}
	return context.WithValue(ctx, lastAnswerKey{}, last), last
}

// get reports a 404 that means "not allowed" for typeName as a 403.
func (l *lastAnswer) get(typeName string) (status int, organizationLevel bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.unnamed && refusesWith404[typeName] {
		return http.StatusForbidden, l.organizationLevel
	}
	return l.status, l.organizationLevel
}

// forget makes way for a new try, which may send nothing and must not be judged
// by the answer to the try before it.
func (l *lastAnswer) forget() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.status, l.organizationLevel, l.unnamed = 0, false, false
}

// NoteAnswers wraps the client's transport to tell a waiting guard how the API
// answered. The API's own 401 and 403 messages rarely point at the credential,
// so the guard adds that to the error. It must stay a transport: once a client
// has middleware of its own, a run with no credentials sends its requests
// anyway instead of listing where it looked for some.
func NoteAnswers(base http.RoundTripper) http.RoundTripper { return answerNoter{base} }

type answerNoter struct{ base http.RoundTripper }

func (t answerNoter) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	last, ok := req.Context().Value(lastAnswerKey{}).(*lastAnswer)
	// A login renews its token alongside the resource's own requests, at any
	// time, and the answer to that says nothing about the resource.
	if !ok || strings.HasSuffix(req.URL.Path, config.TokenEndpoint) {
		return resp, err
	}
	status, unnamed := 0, false
	if err == nil && resp != nil {
		status = resp.StatusCode
		unnamed = status == http.StatusNotFound && resp.Header.Get("anthropic-organization-id") == ""
	}
	last.mu.Lock()
	last.status, last.organizationLevel, last.unnamed = status, organizationLevelPath(req.URL.Path), unnamed
	last.mu.Unlock()
	return resp, err
}

// organizationLevelPath reports whether a request path belongs to the Admin API.
// A base_url can put a prefix in front of it.
func organizationLevelPath(path string) bool {
	return strings.Contains(path+"/", "/v1/organizations/")
}

// watchRefusals returns the context to run a resource or data source with, and
// a function to call once it has run. If the API refused the latest request, the
// first error that the resource or data source added to diags then also says
// which credential the run uses. A gateway has its own credentials, so nothing
// is added there.
func (d *ProviderData) watchRefusals(ctx context.Context, typeName string, diags *diag.Diagnostics) (context.Context, func()) {
	if d == nil || d.Platform != FirstParty || d.Credential == "" {
		return ctx, func() {}
	}
	ctx, last := watchAnswers(ctx)
	before := len(*diags)
	return ctx, func() {
		status, organizationLevel := last.get(typeName)
		// A key that isn't scoped to a workspace gets a 400 for naming none, before
		// the API reads the rest of the request.
		namedNoWorkspace := status == http.StatusBadRequest && d.NoWorkspaceKey && !d.WorkspaceFromBlock && !organizationLevel
		if status != http.StatusUnauthorized && status != http.StatusForbidden && !namedNoWorkspace {
			return
		}
		for i := before; i < len(*diags); i++ {
			refusal := (*diags)[i]
			if refusal.Severity() != diag.SeverityError {
				continue
			}
			var explained diag.Diagnostic = diag.NewErrorDiagnostic(refusal.Summary(), refusal.Detail()+"\n\n"+d.refusalHint(typeName, organizationLevel))
			if at, ok := refusal.(diag.DiagnosticWithPath); ok {
				explained = diag.WithPath(at.Path(), explained)
			}
			(*diags)[i] = explained
			return
		}
	}
}

// refusalHint names the credential, and says what to use instead when it acts at
// the wrong level for the request, or is a key that some organization-level types
// refuse. It says little about single types: which credential the API accepts for
// which type changes over time.
func (d *ProviderData) refusalHint(typeName string, organizationLevel bool) string {
	hint := fmt.Sprintf("This run authenticates with %s.", d.Credential)
	switch {
	case d.WorkspaceFromBlock:
		// It acts at both levels.
	case d.NoWorkspaceKey && !organizationLevel && !takesOrganizationToken[strings.TrimSuffix(typeName, "s")]:
		// A type that takes an organization token refuses every API key, and so does
		// the data source that lists it, so workspace_id does not help there.
		hint += " To manage workspace-level resources with it, set workspace_id in the provider block."
	case d.OrganizationScoped && !organizationLevel:
		hint += fmt.Sprintf(" It is an organization-level credential, and %s is workspace-level. Most workspace-level resources need an API key or `ant auth login` profile for their workspace. The resource's documentation lists any exceptions.", typeName)
	case d.NoWorkspaceKey && organizationLevel:
		hint += " The role of its user or service account limits what it can change. " + NeedAnOrgAdminProfile
	case d.AdminAPIKey && organizationLevel:
		hint += " " + NeedAnOrgAdminProfile
	case !d.OrganizationScoped && organizationLevel:
		hint += fmt.Sprintf(" %s is organization-level, and most such resources need an organization-level credential, such as an `ant auth login --scope org:admin` profile.", typeName)
	}
	return hint
}

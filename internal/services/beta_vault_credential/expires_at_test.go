// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_vault_credential_test

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"

	"github.com/tidwall/gjson"
)

// The API refuses an expires_at in the past on any update, even one that
// leaves it as it was. So an update must send expires_at only when it changes:
// otherwise, once its token had expired, a credential could no longer be
// renamed or given a new token.
func TestAnUpdateSendsExpiresAtOnlyWhenItChanges(t *testing.T) {
	const passed, ahead = `"2020-01-01T00:00:00Z"`, `"2099-01-01T00:00:00Z"`
	for _, tc := range []struct {
		name     string
		from, to string
		// What the update sends, as JSON. Empty means that it leaves the field out.
		token, expiresAt string
	}{
		{"a new display_name", oauth("one", "a", 1, `null`), oauth("two", "a", 1, `null`), "", ""},
		{"new metadata", oauth("one", "a", 1, `null`), oauth("one", "b", 1, `null`), "", ""},
		{"a new token", oauth("one", "a", 1, `null`), oauth("one", "a", 2, `null`), `"token-2"`, ""},
		{"a new expires_at", oauth("one", "a", 1, `null`), oauth("one", "a", 1, ahead), "", ahead},
		{"a new token and expires_at", oauth("one", "a", 1, `null`), oauth("one", "a", 2, ahead), `"token-2"`, ahead},
		{"a new display_name, the old expires_at still configured", oauth("one", "a", 1, passed), oauth("two", "a", 1, passed), "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := &expiredAPI{expiresAt: passed}
			h := newHarness(t, api)
			h.apply(tc.from)

			action := h.apply(tc.to)

			if action != "update" {
				t.Fatalf("the change planned %q, want an update", action)
			}
			updates := api.sent()
			if len(updates) != 1 {
				t.Fatalf("the apply sent %d updates, want 1: %q", len(updates), updates)
			}
			if got := gjson.Get(updates[0], "auth.expires_at").Raw; got != tc.expiresAt {
				t.Errorf("the update sent expires_at=%s, want expires_at=%s: %s", got, tc.expiresAt, updates[0])
			}
			if got := gjson.Get(updates[0], "auth.access_token").Raw; got != tc.token {
				t.Errorf("the update sent access_token=%s, want access_token=%s: %s", got, tc.token, updates[0])
			}
			if got := h.apply(tc.to); got != "no-op" {
				t.Errorf("the plan after the apply is %q, want it empty", got)
			}
		})
	}
}

// oauth is the configuration of an mcp_oauth credential, as JSON, with the
// given expires_at.
func oauth(displayName, team string, token int, expiresAt string) string {
	return fmt.Sprintf(`{
		"vault_id": "vlt_1", "display_name": %q, "metadata": {"team": %q},
		"auth": {"mcp_oauth": {
			"access_token_wo": "token-%d", "access_token_wo_version": %d,
			"mcp_server_url": "https://mcp.example.com/sse", "expires_at": %s
		}}
	}`, displayName, team, token, token, expiresAt)
}

// expiredAPI stands in for one mcp_oauth credential whose token has expired. It
// has no clock and takes any expires_at, so that a test can start from an
// expiry that was still ahead when the credential was created, and can say
// what an update sent.
type expiredAPI struct {
	mu sync.Mutex
	// What the credential holds, as JSON.
	displayName, team, expiresAt string
	updates                      []string
}

func (api *expiredAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	api.mu.Lock()
	defer api.mu.Unlock()
	if r.Method == http.MethodPost {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path == collection+"/vcrd_1" {
			api.updates = append(api.updates, string(body))
		}
		// A field left out stays as it was.
		for path, held := range map[string]*string{
			"display_name": &api.displayName, "metadata.team": &api.team, "auth.expires_at": &api.expiresAt,
		} {
			if v := gjson.GetBytes(body, path); v.Exists() {
				*held = v.Raw
			}
		}
	}
	w.Header().Set("content-type", "application/json")
	_, _ = fmt.Fprintf(w, `{
		"type": "vault_credential", "id": "vcrd_1", "vault_id": "vlt_1", "display_name": %s, "metadata": {"team": %s},
		"auth": {"type": "mcp_oauth", "mcp_server_url": "https://mcp.example.com/sse", "expires_at": %s, "refresh": null},
		"created_at": "2019-01-01T00:00:00Z", "updated_at": "2019-01-01T00:00:00Z", "archived_at": null
	}`, api.displayName, api.team, api.expiresAt)
}

// sent returns the body of each update so far.
func (api *expiredAPI) sent() []string {
	api.mu.Lock()
	defer api.mu.Unlock()
	return api.updates
}

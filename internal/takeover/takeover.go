// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package takeover keeps a delete from removing what a create in the same apply
// took over.
//
// Some creates return the existing object when there is one. Renaming such a
// resource without a moved block, or replacing it under create_before_destroy,
// creates and deletes that one object in the same apply, and a delete that came
// last would leave nothing behind while the apply reports success.
//
// It only sees one provider block in one process. That is usually one apply, but
// `terraform test` keeps a provider that the test file configures for every run
// and the teardown, so a delete has to tell another resource's create from its
// own. A token in private state does that.
package takeover

import (
	"context"
	"crypto/rand"
	"strconv"
	"strings"
	"sync"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// tokenKey is the private state key for the token of the resource's own create.
const tokenKey = "created"

// Place is what the API keeps one object for, such as a spend limit's scope.
type Place struct {
	mu     sync.Mutex
	tokens map[string]string // by ID, the token of the last create that returned it
}

// key includes the client because tests run many applies in one process.
type key struct {
	client *anthropic.Client
	name   string
}

var places sync.Map // map[key]*Place

// Lock makes the creates and deletes at one place take turns. The name starts
// with the resource type, and must be the same from the plan and from state.
func Lock(client *anthropic.Client, name ...string) *Place {
	found, _ := places.LoadOrStore(key{client, strings.Join(name, "/")}, &Place{tokens: map[string]string{}})
	place := found.(*Place)
	place.mu.Lock()
	return place
}

func (p *Place) Unlock() { p.mu.Unlock() }

// Created records the ID that a create returned, and gives the new resource the
// token that its own delete is known by.
func (p *Place) Created(ctx context.Context, id string, private interface {
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}) diag.Diagnostics {
	p.tokens[id] = strconv.Quote(rand.Text())
	return private.SetKey(ctx, tokenKey, []byte(p.tokens[id]))
}

// Taken reports whether another resource's create returned this ID, in which
// case that resource manages the object now and the delete must leave it alone.
// Otherwise the delete goes ahead, and the ID is forgotten.
func (p *Place) Taken(ctx context.Context, id string, private interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}) bool {
	own, _ := private.GetKey(ctx, tokenKey) // fails only on a reserved key
	if token, ok := p.tokens[id]; ok && token != string(own) {
		tflog.Debug(ctx, "Not deleting the object: another resource's create returned it, and manages it now", map[string]any{"id": id})
		return true
	}
	delete(p.tokens, id)
	return false
}

// Refreshed forgets the ID and unlocks. Terraform reads a resource only while it
// plans, so the apply that created the object is over. An imported or tainted
// resource needs this: its delete has no token.
func (p *Place) Refreshed(id string) {
	delete(p.tokens, id)
	p.Unlock()
}

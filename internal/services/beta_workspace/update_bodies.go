// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

package beta_workspace

import (
	"encoding/json"

	"github.com/anthropics/terraform-provider-anthropic/internal/platform"
)

// updateBodies are the request bodies of one update, in the order to send them.
// There are none when the plan changes nothing the API holds, which it would
// refuse as an empty body.
//
// AWS takes `tags` only as the one field of an update, so there they go in a
// request of their own. They go first because they can be changed back if the
// rest is then refused, unlike a write-once field such as `external_key_id`.
func (r *BetaWorkspaceResource) updateBodies(plan, state BetaWorkspaceModel) ([][]byte, error) {
	body, err := plan.MarshalJSONForUpdate(state)
	if err != nil {
		return nil, err
	}
	if string(body) == "{}" {
		return nil, nil
	}
	if r.platform != platform.AWS {
		return [][]byte{body}, nil
	}
	var rest map[string]json.RawMessage
	if err := json.Unmarshal(body, &rest); err != nil {
		return nil, err
	}
	tags, changed := rest["tags"]
	if !changed || len(rest) == 1 {
		return [][]byte{body}, nil
	}
	delete(rest, "tags")
	first, err := json.Marshal(map[string]json.RawMessage{"tags": tags})
	if err != nil {
		return nil, err
	}
	second, err := json.Marshal(rest)
	if err != nil {
		return nil, err
	}
	return [][]byte{first, second}, nil
}

// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Package choiceupgrade upgrades saved state from the schema version in which
// a choice among values that take no settings of their own was a string, such
// as "high". It is now an object, such as `{ high = {} }`, and Terraform cannot
// plan or destroy a resource whose saved choices do not fit.
package choiceupgrade

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// FromStrings is the upgrader from that version. typeName is the resource type,
// for the commands in the error message. It upgrades to the current schema, so
// it is right only while that is version 1, which a test checks.
func FromStrings(typeName string) resource.StateUpgrader {
	return resource.StateUpgrader{StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
		schema := resp.State.Schema.Type().TerraformType(ctx)
		var state map[string]any
		decoder := json.NewDecoder(bytes.NewReader(req.RawState.JSON))
		decoder.UseNumber() // a float64 would round a large integer
		err := decoder.Decode(&state)
		if err == nil {
			_, err = toObjects(state, schema, path.Empty(), func(at path.Path) bool {
				attribute, diags := resp.State.Schema.AttributeAtPath(ctx, at)
				return !diags.HasError() && attribute.IsComputed() && !attribute.IsOptional()
			})
		}
		if err == nil {
			upgraded, _ := json.Marshal(state) // what JSON decoded always encodes
			// An attribute that the schema no longer has is dropped, as it is when the
			// saved state is already at the current version.
			resp.State.Raw, err = tfprotov6.RawState{JSON: upgraded}.UnmarshalWithOpts(schema,
				tfprotov6.UnmarshalOpts{ValueFromJSONOpts: tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true}})
		}
		if err != nil {
			steps := fmt.Sprintf("import it again:\n\n  terraform state rm %[1]s.<name>\n  terraform import %[1]s.<name> %[2]v", typeName, state["id"])
			if _, ok := schema.(tftypes.Object).AttributeTypes["id"]; !ok { // such a type has no import, and an apply takes it up again
				steps = fmt.Sprintf("apply:\n\n  terraform state rm %s.<name>\n  terraform apply", typeName)
			}
			resp.Diagnostics.AddError("Unable to upgrade the saved state", fmt.Sprintf("%s.\n\nTo continue, remove the resource from the state and %s", err, steps))
		}
	}}
}

// toObjects returns value, which sits at `at` in the state, with each string
// found where the schema has an object replaced by that object with the
// attribute the string names, empty. Lists and objects are rewritten in place.
// A string that names no attribute is an error, unless readOnly says that only
// the API sets what sits there.
func toObjects(value any, schema tftypes.Type, at path.Path, readOnly func(path.Path) bool) (_ any, err error) {
	below := func(child any, part tftypes.Type, where path.Path) any {
		child, childErr := toObjects(child, part, where, readOnly)
		err = errors.Join(err, childErr)
		return child
	}
	var element tftypes.Type
	switch schema := schema.(type) {
	case tftypes.Object:
		switch value := value.(type) {
		case string:
			choice := strings.ToLower(value) // the string form accepted any letter case
			if _, ok := schema.AttributeTypes[choice]; ok {
				return map[string]any{choice: map[string]any{}}, nil
			}
			if readOnly(at) {
				return map[string]any{}, nil // what a refresh saves for a value it does not know
			}
			return value, fmt.Errorf("%s is %q, which this version of the provider does not know", at, value)
		case map[string]any:
			for name, child := range value {
				if attribute, ok := schema.AttributeTypes[name]; ok {
					value[name] = below(child, attribute, at.AtName(name))
				}
			}
		}
		return value, err
	case tftypes.List:
		element = schema.ElementType
	case tftypes.Set:
		element = schema.ElementType
	case tftypes.Map:
		element = schema.ElementType
	default:
		return value, nil
	}
	switch value := value.(type) {
	case []any:
		for i, child := range value {
			value[i] = below(child, element, at.AtListIndex(i))
		}
	case map[string]any:
		for key, child := range value {
			value[key] = below(child, element, at.AtMapKey(key))
		}
	}
	return value, err
}

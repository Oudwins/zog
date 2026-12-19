package zog

import (
	"maps"
	"reflect"
	"slices"

	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
)

// Adds an unrecognized_keys issue if the input has keys the shape did not ask for
func (v *DynamicStructSchema) checkStrict(ctx *p.SchemaCtx, structType reflect.Type, t *p.KeyTracker) {
	// Fast path: every input key matched a shape key
	if t.Present >= t.Len() {
		return
	}

	// Slow path: walk the shape again to find the input keys it knows. Known keys set to null also land here
	known := make(map[string]struct{}, len(v.fields))
	for i := range v.fields {
		key := v.fields[i].name
		field, ok := v.fields[i].resolve(structType)
		if !ok {
			continue
		}
		_, k := t.DataProvider.GetByField(field, key)
		known[k] = struct{}{}
	}

	var keys []string
	for k := range t.Keys() {
		if _, ok := known[k]; !ok {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return
	}
	slices.Sort(keys)

	// Copy so the issue params never touch the shared test
	test := *v.strict
	test.Params = maps.Clone(v.strict.Params)
	if test.Params == nil {
		test.Params = map[string]any{}
	}
	test.Params[zconst.IssueCodeUnrecognizedKeys] = keys
	ctx.AddIssue(ctx.IssueFromTest(&test, t.GetUnderlying()))
}

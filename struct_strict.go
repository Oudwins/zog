package zog

import (
	"maps"
	"slices"

	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
)

// Adds an unrecognized_keys issue if the input has keys the shape did not ask for
func (v *DynamicStructSchema) checkStrict(ctx *p.SchemaCtx, plan *structPlan, dp p.DataProvider, present int) {
	// Fast path: every input key matched a shape key
	if present >= dp.Len() {
		return
	}

	// Slow path: walk the shape again to find the input keys it knows. Known keys set to null also land here
	known := make(map[string]struct{}, len(plan.fields))
	for i := range plan.fields {
		f := &plan.fields[i]
		if !f.found {
			continue
		}
		_, k := dp.GetByField(f.meta, f.name)
		known[k] = struct{}{}
	}

	var keys []string
	for k := range dp.Keys() {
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
	ctx.AddIssue(ctx.IssueFromTest(&test, dp.GetUnderlying()))
}

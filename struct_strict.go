package zog

import (
	"maps"
	"reflect"
	"slices"
	"sync"

	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
)

// keyTracker wraps a DataProvider and counts how many shape keys have a value in the input.
// Two fields reading the same input key are counted twice, which can hide unknown keys
type keyTracker struct {
	p.DataProvider
	present int
}

var keyTrackerPool = sync.Pool{
	New: func() any {
		return &keyTracker{}
	},
}

func newKeyTracker(dp p.DataProvider) *keyTracker {
	t := keyTrackerPool.Get().(*keyTracker)
	t.DataProvider = dp
	t.present = 0
	return t
}

func (t *keyTracker) Free() {
	t.DataProvider = nil
	keyTrackerPool.Put(t)
}

func (t *keyTracker) GetByField(field reflect.StructField, fallback string) (any, string) {
	val, key := t.DataProvider.GetByField(field, fallback)
	if val != nil {
		t.present++
	}
	return val, key
}

// Adds an unrecognized_keys issue if the input has keys the shape did not ask for
func (v *StructSchema) checkStrict(ctx *p.SchemaCtx, structType reflect.Type, t *keyTracker) {
	// Fast path: every input key matched a shape key
	if t.present >= t.Len() {
		return
	}

	// Slow path: walk the shape again to find the input keys it knows. Known keys set to null also land here
	known := make([]string, 0, len(v.schema))
	for key := range v.schema {
		field, ok := structType.FieldByName(structFieldName(key))
		if !ok {
			continue
		}
		_, k := t.DataProvider.GetByField(field, key)
		known = append(known, k)
	}

	var keys []string
	for k := range t.Keys() {
		if !slices.Contains(known, k) {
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

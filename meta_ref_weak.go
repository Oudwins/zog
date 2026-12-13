//go:build go1.24

package zog

import (
	"runtime"
	"weak"
)

func newSchemaMetaRef[T any](s *T) schemaMetaRef {
	key := weak.Make(s)
	return schemaMetaRef{
		key: key,
		onCollect: func(cleanup func(key any)) {
			runtime.AddCleanup(s, cleanup, any(key))
		},
	}
}

// collector holds the registry weakly, so a pending cleanup does not keep the registry (and the schemas in its id map) alive.
func (r *DefaultZogMetaRegistry) collector() func(key any) {
	registry := weak.Make(r)
	return func(key any) {
		if r := registry.Value(); r != nil {
			r.collect(key)
		}
	}
}

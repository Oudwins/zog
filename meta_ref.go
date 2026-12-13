package zog

import (
	"runtime"
	"weak"
)

func newSchemaMetaRef[T any](s *T) schemaMetaRef {
	key := weak.Make(s)
	return schemaMetaRef{
		key:   key,
		owner: s,
		onCollect: func(cleanup func(key any)) runtime.Cleanup {
			return runtime.AddCleanup(s, cleanup, any(key))
		},
	}
}

// collector holds the registry weakly, so a pending cleanup does not keep the registry (and the schemas in its id map) alive.
// It must be called with r.mux held.
func (r *DefaultZogMetaRegistry) collector() func(key any) {
	if r.self == nil {
		r.self = &metaRegistryHandle{r: r}
	}
	handle := weak.Make(r.self)
	return func(key any) {
		if h := handle.Value(); h != nil {
			h.r.collect(key)
		}
	}
}

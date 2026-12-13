//go:build !go1.24

package zog

// Before Go 1.24 there are no weak pointers, so registries keep schemas alive.
func newSchemaMetaRef[T any](s *T) schemaMetaRef {
	return schemaMetaRef{key: s, onCollect: func(func(any)) {}}
}

func (r *DefaultZogMetaRegistry) collector() func(key any) {
	return r.collect
}

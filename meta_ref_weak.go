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

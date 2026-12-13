//go:build go1.24

package zog

import (
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDefaultZogMetaRegistryDoesNotKeepSchemasAlive(t *testing.T) {
	registry := &DefaultZogMetaRegistry{}
	kept := String()
	registry.Add(kept, SchemaMetadata{"kept": true})
	func() {
		registry.Add(String(), SchemaMetadata{"collected": true})
	}()

	count := func() int {
		registry.mux.RLock()
		defer registry.mux.RUnlock()
		return len(registry.m)
	}
	require.Equal(t, 2, count())
	require.Eventually(t, func() bool {
		runtime.GC()
		return count() == 1
	}, 5*time.Second, 10*time.Millisecond)
	require.Equal(t, SchemaMetadata{"kept": true}, registry.Get(kept))
	runtime.KeepAlive(kept)
}

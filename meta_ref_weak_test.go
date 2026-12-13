//go:build go1.24

package zog

import (
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/Oudwins/zog/zconst"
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

func TestDroppedMetaRegistryWithIDCanBeCollected(t *testing.T) {
	registry := func() weak.Pointer[DefaultZogMetaRegistry] {
		r := &DefaultZogMetaRegistry{}
		r.Add(String(), SchemaMetadata{zconst.MetaKeyID: "id"})
		return weak.Make(r)
	}()
	require.Eventually(t, func() bool {
		runtime.GC()
		return registry.Value() == nil
	}, 5*time.Second, 10*time.Millisecond)
}

var packageLevelMetaRegistry DefaultZogMetaRegistry

func TestPackageLevelMetaRegistry(t *testing.T) {
	schema := String()
	packageLevelMetaRegistry.Add(schema, SchemaMetadata{"a": 1})
	require.Equal(t, SchemaMetadata{"a": 1}, packageLevelMetaRegistry.Get(schema))
}

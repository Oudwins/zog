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
	collected := String()
	registry.Add(collected, SchemaMetadata{"collected": true})

	count := func() int {
		registry.mux.RLock()
		defer registry.mux.RUnlock()
		return len(registry.m)
	}
	require.Equal(t, 2, count())
	runtime.KeepAlive(collected)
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

func TestDefaultZogMetaRegistryStopsCleanups(t *testing.T) {
	registry := &DefaultZogMetaRegistry{}
	schema := String()
	other := String()
	cleanups := func() int {
		registry.mux.RLock()
		defer registry.mux.RUnlock()
		return len(registry.cleanups)
	}

	for range 3 {
		registry.Add(schema, SchemaMetadata{"a": 1})
		registry.Add(schema, SchemaMetadata{"b": 2})
		require.Equal(t, 1, cleanups())
		registry.Remove(schema)
		require.Equal(t, 0, cleanups())
	}

	registry.Add(schema, SchemaMetadata{"a": 1})
	registry.Add(other, SchemaMetadata{"a": 1})
	require.Equal(t, 2, cleanups())
	registry.Clear()
	require.Equal(t, 0, cleanups())
	runtime.KeepAlive(schema)
	runtime.KeepAlive(other)
}

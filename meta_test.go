package zog

import (
	"sync"
	"testing"

	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/require"
)

func TestDefaultZogMetaRegistry(t *testing.T) {
	for name, registry := range map[string]ZogMetaRegistry{
		"constructor": NewMetaRegistry(),
		"zero value":  &DefaultZogMetaRegistry{},
	} {
		t.Run(name, func(t *testing.T) {
			schema := String()
			other := String()

			require.Nil(t, registry.Get(schema))
			require.False(t, registry.Has(schema))

			registry.Add(schema, SchemaMetadata{zconst.MetaKeyDescription: "description"})
			registry.Add(schema, SchemaMetadata{"example": "value"})
			require.True(t, registry.Has(schema))
			require.False(t, registry.Has(other))
			require.Equal(t, SchemaMetadata{zconst.MetaKeyDescription: "description", "example": "value"}, registry.Get(schema))

			registry.Get(schema)["example"] = "changed"
			require.Equal(t, "value", registry.Get(schema)["example"])

			registry.Remove(schema)
			require.False(t, registry.Has(schema))
			require.Nil(t, registry.Get(schema))

			registry.Add(schema, SchemaMetadata{"a": 1})
			registry.Add(other, SchemaMetadata{"b": 2})
			registry.Clear()
			require.False(t, registry.Has(schema))
			require.False(t, registry.Has(other))
		})
	}
}

func TestDefaultZogMetaRegistryIDs(t *testing.T) {
	registry := NewMetaRegistry()
	schema := String()
	other := String()

	require.Nil(t, registry.GetByID("email"))
	registry.Add(schema, SchemaMetadata{zconst.MetaKeyID: "email"})
	require.Equal(t, schema, registry.GetByID("email"))

	registry.Add(schema, SchemaMetadata{zconst.MetaKeyID: "email"})
	require.Equal(t, schema, registry.GetByID("email"))

	require.PanicsWithValue(t, `Zog Panic: Schema Definition Error
 Schema metadata id "email" is already registered to another schema in this registry
For more information see: https://zog.dev/panics#schema-definition-errors`, func() {
		registry.Add(other, SchemaMetadata{zconst.MetaKeyID: "email", "title": "other"})
	})
	require.False(t, registry.Has(other))

	require.Panics(t, func() { registry.Add(other, SchemaMetadata{zconst.MetaKeyID: 1}) })
	require.False(t, registry.Has(other))

	registry.Add(schema, SchemaMetadata{zconst.MetaKeyID: "user-email"})
	require.Nil(t, registry.GetByID("email"))
	require.Equal(t, schema, registry.GetByID("user-email"))

	registry.Remove(schema)
	require.Nil(t, registry.GetByID("user-email"))

	registry.Add(other, SchemaMetadata{zconst.MetaKeyID: "email"})
	registry.Clear()
	require.Nil(t, registry.GetByID("email"))
}

func TestDefaultZogMetaRegistryConcurrentUse(t *testing.T) {
	registry := NewMetaRegistry()
	schema := String()
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			registry.Add(schema, SchemaMetadata{"i": i})
			registry.Add(String(), SchemaMetadata{"i": i})
			_ = registry.Get(schema)
			_ = registry.Has(schema)
		}()
	}
	wg.Wait()
	require.Contains(t, registry.Get(schema), "i")
}

func TestSchemaMetadataFluentMethods(t *testing.T) {
	schema := String().
		Meta(zconst.MetaKeyTitle, "title").
		MetaFunc(func() SchemaMetadata { return SchemaMetadata{"global": "value"} }).
		Describe("global description")

	require.Equal(t, "global description", schema.Description())
	require.Equal(t, SchemaMetadata{
		zconst.MetaKeyTitle:       "title",
		"global":                  "value",
		zconst.MetaKeyDescription: "global description",
	}, schema.GetMeta())
	require.Empty(t, String().Description())
	require.Nil(t, String().GetMeta())

	registry := NewMetaRegistry()
	schema.
		Registry(registry, zconst.MetaKeyDescription, "registry description").
		RegistryFunc(func() (ZogMetaRegistry, SchemaMetadata) {
			return registry, SchemaMetadata{"registry": "value"}
		})

	require.Equal(t, SchemaMetadata{zconst.MetaKeyDescription: "registry description", "registry": "value"}, registry.Get(schema))
	require.Equal(t, "global description", schema.Description())
}

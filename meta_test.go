package zog

import (
	"runtime"
	"sync"
	"testing"
	"time"
	"weak"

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

// embeddedInterface inherits the metaRef of whichever schema it holds.
type embeddedInterface struct{ ZogSchema }

// embeddedSchema inherits the embedded schema's methods, including metaRef.
type embeddedSchema struct{ *StringSchema[string] }

// embeddedSchemaValue cannot be compared because of its slice field.
type embeddedSchemaValue struct {
	*StringSchema[string]
	tags []string
}

func TestDefaultZogMetaRegistrySharesMetadataWithEmbeddedSchema(t *testing.T) {
	for name, wrap := range map[string]func(*StringSchema[string]) ZogSchema{
		"embedded interface":    func(s *StringSchema[string]) ZogSchema { return &embeddedInterface{s} },
		"embedded schema":       func(s *StringSchema[string]) ZogSchema { return &embeddedSchema{s} },
		"embedded schema value": func(s *StringSchema[string]) ZogSchema { return embeddedSchemaValue{s, nil} },
	} {
		t.Run(name, func(t *testing.T) {
			registry := NewMetaRegistry()
			inner := String()
			outer := wrap(inner)

			registry.Add(outer, SchemaMetadata{"a": 1})
			registry.Add(inner, SchemaMetadata{"b": 2})
			require.True(t, registry.Has(inner))
			require.Equal(t, SchemaMetadata{"a": 1, "b": 2}, registry.Get(outer))
			require.Equal(t, SchemaMetadata{"a": 1, "b": 2}, registry.Get(inner))

			registry.Add(outer, SchemaMetadata{zconst.MetaKeyID: "id"})
			registry.Add(outer, SchemaMetadata{zconst.MetaKeyID: "id"})
			require.Equal(t, outer, registry.GetByID("id"))
			registry.Add(inner, SchemaMetadata{zconst.MetaKeyID: "id"})
			require.Equal(t, inner, registry.GetByID("id"))
			require.Panics(t, func() { registry.Add(String(), SchemaMetadata{zconst.MetaKeyID: "id"}) })

			registry.Remove(outer)
			require.False(t, registry.Has(inner))
			require.Nil(t, registry.GetByID("id"))
		})
	}
}

func TestBindHasItsOwnMetadata(t *testing.T) {
	registry := NewMetaRegistry()
	inner := Struct(Shape{})
	bound := Bind[struct{}](inner)
	registry.Add(inner, SchemaMetadata{"a": "inner"})
	registry.Add(bound, SchemaMetadata{"a": "bound"})
	require.Equal(t, SchemaMetadata{"a": "inner"}, registry.Get(inner))
	require.Equal(t, SchemaMetadata{"a": "bound"}, registry.Get(bound))
}

func TestEmbeddedSchemaMetadataMethods(t *testing.T) {
	inner := String()
	outer := &embeddedSchema{inner}
	outer.Describe("description")
	require.Equal(t, SchemaMetadata{zconst.MetaKeyDescription: "description"}, inner.GetMeta())
	require.Equal(t, SchemaMetadata{zconst.MetaKeyDescription: "description"}, outer.GetMeta())
}

func TestDefaultZogMetaRegistryDoesNotKeepSchemasAlive(t *testing.T) {
	registry := NewMetaRegistry()
	withID := String()
	registry.Add(withID, SchemaMetadata{zconst.MetaKeyID: "id"})
	withIDRef := weak.Make(withID)
	withoutID := String()
	registry.Add(withoutID, SchemaMetadata{"a": 1})
	withoutIDRef := weak.Make(withoutID)

	require.Eventually(t, func() bool {
		runtime.GC()
		return withoutIDRef.Value() == nil
	}, 5*time.Second, 10*time.Millisecond)
	require.NotNil(t, withIDRef.Value())
	require.Equal(t, SchemaMetadata{zconst.MetaKeyID: "id"}, registry.Get(registry.GetByID("id")))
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

// These schemas are package-level and only wrap other package-level values, so without go:noinline on their constructors
// the compiler allocates them statically. Go 1.24 cannot make weak pointers to static values.
var (
	staticInner      = String()
	staticPtr        = Ptr(staticInner)
	staticBoxed      = Boxed[string, string](staticInner, staticConvert, staticConvert)
	staticPreprocess = Preprocess(staticConvert, staticInner)
	staticCustom     = Use(nil)
)

func staticConvert(s string, _ Ctx) (string, error) { return s, nil }

func TestPackageLevelSchemaMetadata(t *testing.T) {
	for name, schema := range map[string]ZogSchema{
		"Ptr":        staticPtr,
		"Boxed":      staticBoxed,
		"Preprocess": staticPreprocess,
		"Use":        staticCustom,
	} {
		t.Run(name, func(t *testing.T) {
			registry := NewMetaRegistry()
			require.Nil(t, registry.Get(schema))
			registry.Add(schema, SchemaMetadata{"a": 1})
			require.Equal(t, SchemaMetadata{"a": 1}, registry.Get(schema))
		})
	}
}

type schemaWithMetadata[S ZogSchema] interface {
	ZogSchema
	Meta(k zconst.ZogMetaKey, v any) S
	MetaFunc(f func() SchemaMetadata) S
	Registry(r ZogMetaRegistry, k zconst.ZogMetaKey, v any) S
	RegistryFunc(f func() (ZogMetaRegistry, SchemaMetadata)) S
	Describe(description string) S
	GetMeta() SchemaMetadata
}

func TestSchemaMetadataMethods(t *testing.T) {
	t.Run("AnySchema", func(t *testing.T) { testSchemaMetadataMethods(t, func() *AnySchema { return EXPERIMENTAL_ANY() }) })
	t.Run("BoolSchema", func(t *testing.T) { testSchemaMetadataMethods(t, func() *BoolSchema[bool] { return Bool() }) })
	t.Run("BoxedSchema", func(t *testing.T) {
		testSchemaMetadataMethods(t, func() *BoxedSchema[*string, string] {
			return Boxed[*string, string](String(), nil, nil)
		})
	})
	t.Run("CustomSchema", func(t *testing.T) { testSchemaMetadataMethods(t, func() *CustomSchema { return Use(nil) }) })
	t.Run("Custom", func(t *testing.T) {
		testSchemaMetadataMethods(t, func() *Custom[string] {
			return CustomFunc(func(*string, Ctx) bool { return true })
		})
	})
	t.Run("MapSchema", func(t *testing.T) {
		testSchemaMetadataMethods(t, func() *MapSchema[string, int] {
			return EXPERIMENTAL_MAP[string, int](String(), Int())
		})
	})
	t.Run("NumberSchema", func(t *testing.T) { testSchemaMetadataMethods(t, func() *NumberSchema[int] { return Int() }) })
	t.Run("PointerSchema", func(t *testing.T) {
		testSchemaMetadataMethods(t, func() *PointerSchema[string] { return Ptr(String()) })
	})
	t.Run("PreprocessSchema", func(t *testing.T) {
		testSchemaMetadataMethods(t, func() *PreprocessSchema[string, string] {
			return Preprocess(func(data string, _ Ctx) (string, error) { return data, nil }, String())
		})
	})
	t.Run("SliceSchema", func(t *testing.T) {
		testSchemaMetadataMethods(t, func() *SliceSchema[string] { return Slice(String()) })
	})
	t.Run("StringSchema", func(t *testing.T) { testSchemaMetadataMethods(t, func() *StringSchema[string] { return String() }) })
	t.Run("StructSchema", func(t *testing.T) {
		type user struct{ Name string }
		type userShape struct {
			ZShapeFor[user]
			Name SchemaFor[string]
		}
		testSchemaMetadataMethods(t, func() *StructSchema[user] { return Struct(userShape{Name: String()}) })
	})
	t.Run("DynamicStructSchema", func(t *testing.T) {
		testSchemaMetadataMethods(t, func() *DynamicStructSchema { return Struct(Shape{"name": String()}) })
	})
	t.Run("TimeSchema", func(t *testing.T) { testSchemaMetadataMethods(t, func() *TimeSchema { return Time() }) })
	t.Run("UnionSchema", func(t *testing.T) {
		testSchemaMetadataMethods(t, func() *UnionSchema[string] { return EXPERIMENTAL_UNION(Group(String(), String().Email())) })
	})
	t.Run("DynamicUnionSchema", func(t *testing.T) {
		testSchemaMetadataMethods(t, func() *DynamicUnionSchema { return EXPERIMENTAL_UNION_DYNAMIC([]ZogSchema{String(), Int()}) })
	})
	t.Run("lazySchema", func(t *testing.T) {
		testSchemaMetadataMethods(t, func() *lazySchema { return lazy(func() ZogSchema { return String() }) })
	})
	t.Run("LazySchema", func(t *testing.T) {
		testSchemaMetadataMethods(t, func() *LazySchema[string] {
			return &LazySchema[string]{lazy(func() ZogSchema { return String() })}
		})
	})
	t.Run("boundSchema", func(t *testing.T) {
		testSchemaMetadataMethods(t, func() *boundSchema[struct{}] {
			return Bind[struct{}](Struct(Shape{})).(*boundSchema[struct{}])
		})
	})
}

func testSchemaMetadataMethods[S schemaWithMetadata[S]](t *testing.T, newSchema func() S) {
	t.Run("Meta", func(t *testing.T) {
		schema := newSchema()
		require.Equal(t, schema, schema.Meta(zconst.MetaKeyTitle, "title").Meta("other", 1))
		require.Equal(t, SchemaMetadata{zconst.MetaKeyTitle: "title", "other": 1}, GlobalMetaRegistry.Get(schema))
	})

	t.Run("MetaFunc", func(t *testing.T) {
		schema := newSchema()
		require.Equal(t, schema, schema.MetaFunc(func() SchemaMetadata { return SchemaMetadata{"a": 1, "b": 2} }))
		require.Equal(t, SchemaMetadata{"a": 1, "b": 2}, GlobalMetaRegistry.Get(schema))
	})

	t.Run("Registry", func(t *testing.T) {
		schema := newSchema()
		registry := NewMetaRegistry()
		require.Equal(t, schema, schema.Registry(registry, zconst.MetaKeyTitle, "title"))
		require.Equal(t, SchemaMetadata{zconst.MetaKeyTitle: "title"}, registry.Get(schema))
		require.False(t, GlobalMetaRegistry.Has(schema))
	})

	t.Run("RegistryFunc", func(t *testing.T) {
		schema := newSchema()
		registry := NewMetaRegistry()
		require.Equal(t, schema, schema.RegistryFunc(func() (ZogMetaRegistry, SchemaMetadata) {
			return registry, SchemaMetadata{"a": 1}
		}))
		require.Equal(t, SchemaMetadata{"a": 1}, registry.Get(schema))
		require.False(t, GlobalMetaRegistry.Has(schema))
	})

	t.Run("Describe", func(t *testing.T) {
		schema := newSchema()
		require.Equal(t, schema, schema.Describe("description"))
		require.Equal(t, SchemaMetadata{zconst.MetaKeyDescription: "description"}, GlobalMetaRegistry.Get(schema))
	})

	t.Run("GetMeta", func(t *testing.T) {
		schema := newSchema()
		require.Nil(t, schema.GetMeta())
		schema.Meta("a", 1)
		meta := schema.GetMeta()
		require.Equal(t, SchemaMetadata{"a": 1}, meta)
		meta["a"] = 2
		require.Equal(t, SchemaMetadata{"a": 1}, schema.GetMeta())
	})
}

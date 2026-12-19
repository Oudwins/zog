package zjsonschema_test

import (
	"encoding/json"
	"testing"

	"github.com/Oudwins/zog"
	zjsonschema "github.com/Oudwins/zog/pkgs/zss/jsonschema"
	googlejsonschema "github.com/google/jsonschema-go/jsonschema"
	"github.com/stretchr/testify/require"
)

type recursiveNode struct {
	Value    string
	Children []*recursiveNode
}

type recursiveA struct {
	Name  string
	NextA *recursiveA
}

type recursiveB struct {
	Count float64
	NextB *recursiveB
}

type recursiveRoot struct {
	A *recursiveA
	B *recursiveB
}

func resolveJSONSchema(t *testing.T, schema zjsonschema.Schema) *googlejsonschema.Resolved {
	t.Helper()
	data, err := json.Marshal(schema)
	require.NoError(t, err)
	var parsed googlejsonschema.Schema
	require.NoError(t, json.Unmarshal(data, &parsed))
	resolved, err := parsed.Resolve(nil)
	require.NoError(t, err)
	return resolved
}

func instance(t *testing.T, raw string) any {
	t.Helper()
	var v any
	require.NoError(t, json.Unmarshal([]byte(raw), &v))
	return v
}

func TestFromZSSRecursiveSchemaValidatesNestedData(t *testing.T) {
	s := zog.EXPERIMENTAL_RECURSIVE(func(self zog.RecursiveSchema[*zog.DynamicPointerSchema]) *zog.DynamicPointerSchema {
		return zog.Ptr(zog.Struct(zog.Shape{
			"value":    zog.String().Min(1).Required(),
			"children": zog.Slice(self()),
		}))
	})

	schema, err := zjsonschema.FromZSS(zog.EXPERIMENTAL_TO_ZSS[*recursiveNode](s), zjsonschema.Options{})
	require.NoError(t, err)
	require.NotContains(t, schema, "$defs")
	children := schema["properties"].(zjsonschema.Schema)["children"].(zjsonschema.Schema)
	require.Equal(t, zjsonschema.Schema{"$ref": "#"}, children["items"])
	resolved := resolveJSONSchema(t, schema)

	require.NoError(t, resolved.Validate(instance(t, `{"value":"a","children":[{"value":"b","children":[{"value":"c"}]}]}`)))
	require.Error(t, resolved.Validate(instance(t, `{"value":"a","children":[{"value":"b","children":[{"value":""}]}]}`)))
	require.Error(t, resolved.Validate(instance(t, `{"value":"a","children":[{"value":"b","children":[{"value":1}]}]}`)))
}

func TestFromZSSMultipleRecursiveSchemasValidateNestedData(t *testing.T) {
	a := zog.EXPERIMENTAL_RECURSIVE(func(self zog.RecursiveSchema[*zog.DynamicPointerSchema]) *zog.DynamicPointerSchema {
		return zog.Ptr(zog.Struct(zog.Shape{"name": zog.String().Required(), "nextA": self()}))
	})
	b := zog.EXPERIMENTAL_RECURSIVE(func(self zog.RecursiveSchema[*zog.DynamicPointerSchema]) *zog.DynamicPointerSchema {
		return zog.Ptr(zog.Struct(zog.Shape{"count": zog.Float64().Required(), "nextB": self()}))
	})

	schema, err := zjsonschema.FromZSS(zog.EXPERIMENTAL_TO_ZSS[recursiveRoot](zog.Struct(zog.Shape{"a": a, "b": b})), zjsonschema.Options{})
	require.NoError(t, err)
	require.Len(t, schema["$defs"], 2)
	resolved := resolveJSONSchema(t, schema)

	require.NoError(t, resolved.Validate(instance(t, `{"a":{"name":"x","nextA":{"name":"y"}},"b":{"count":1,"nextB":{"count":2}}}`)))
	require.Error(t, resolved.Validate(instance(t, `{"a":{"name":"x","nextA":{"name":2}}}`)))
	require.Error(t, resolved.Validate(instance(t, `{"b":{"count":1,"nextB":{"count":"2"}}}`)))
}

func TestFromZSSRecursiveRootKeepsUpdaterConstraints(t *testing.T) {
	type Node struct {
		Children []*Node
	}
	s := zog.EXPERIMENTAL_RECURSIVE(func(self zog.RecursiveSchema[*zog.DynamicPointerSchema]) *zog.DynamicPointerSchema {
		return zog.Ptr(zog.Struct(zog.Shape{
			"children": zog.Slice(self(func(original *zog.DynamicPointerSchema) *zog.DynamicPointerSchema { c := *original; return c.NotNil() })),
		}))
	})

	schema, err := zjsonschema.FromZSS(zog.EXPERIMENTAL_TO_ZSS[*Node](s), zjsonschema.Options{})
	require.NoError(t, err)
	resolved := resolveJSONSchema(t, schema)

	require.Error(t, resolved.Validate(instance(t, `{"children":[null]}`)))
	require.NoError(t, resolved.Validate(instance(t, `{"children":[{"children":[]}]}`)))
}

func TestFromZSSRecursiveUpdaterResolvedViaGetTypeKeepsConstraints(t *testing.T) {
	type Node struct {
		Children []*Node
	}
	s := zog.EXPERIMENTAL_RECURSIVE(func(self zog.RecursiveSchema[*zog.DynamicStructSchema]) *zog.DynamicStructSchema {
		return zog.Struct(zog.Shape{
			"children": zog.Slice(zog.Ptr(self(func(original *zog.DynamicStructSchema) *zog.DynamicStructSchema { c := *original; return c.Strict() }))),
		})
	})

	schema, err := zjsonschema.FromZSS(zog.EXPERIMENTAL_TO_ZSS[Node](s), zjsonschema.Options{})
	require.NoError(t, err)
	resolved := resolveJSONSchema(t, schema)

	require.Error(t, resolved.Validate(instance(t, `{"children":[{"extra":1}]}`)))
	require.NoError(t, resolved.Validate(instance(t, `{"children":[{"children":[]}]}`)))
}

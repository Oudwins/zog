package internals

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

type Embedded struct{ Promoted map[string]any }

func TestStructDataProviderGetNestedProvider(t *testing.T) {
	type source struct {
		*Embedded
		Exported   map[string]any
		unexported map[string]any
	}
	nested := map[string]any{"a": 1}
	dp, err := TryNewAnyDataProvider(source{Exported: nested, unexported: nested})
	assert.NoError(t, err)

	assert.Equal(t, 1, dp.GetNestedProvider("Exported").Get("a"))
	for _, key := range []string{"unexported", "Promoted", "missing"} {
		assert.Nil(t, dp.Get(key), key)
		assert.Equal(t, &EmptyDataProvider{}, dp.GetNestedProvider(key), key)
	}
}

func TestGetKeyFromFieldEmptyTags(t *testing.T) {
	jsonTag := "json"
	for _, structTag := range []reflect.StructTag{`zog:""`, `json:"" zog:""`, `json:",omitempty" zog:""`} {
		field := reflect.StructField{Name: "City", Tag: structTag}
		assert.Equal(t, "City", GetKeyFromField(field, "City", &jsonTag), structTag)
	}
}

// Struct schemas skip GetByField for the providers that report a tag, so both ways have to agree
func TestProviderTagMatchesGetByField(t *testing.T) {
	type input struct{ Name string }
	field, _ := reflect.TypeFor[struct {
		Name string `json:"Name" zog:"other"`
	}]().FieldByName("Name")
	tag := "json"
	for _, dp := range []DataProvider{
		NewMapDataProvider(map[string]any{"Name": "a", "other": "b"}, &tag),
		NewMapDataProvider(map[string]any{"Name": "a", "other": "b"}, nil),
		NewMapDataProvider(map[string]string{"Name": "a", "other": "b"}, &tag),
		NewMapDataProvider(map[string]any{}, &tag),
		&StructDataProvider{value: reflect.ValueOf(input{Name: "a"}), tag: &tag},
		&StructDataProvider{value: reflect.ValueOf(input{Name: "a"})},
	} {
		tag, ok := ProviderTag(dp)
		assert.True(t, ok)
		val, key := dp.GetByField(field, "fallback")
		assert.Equal(t, key, GetKeyFromField(field, "fallback", &tag))
		assert.Equal(t, val, dp.Get(key))
	}

	_, ok := ProviderTag(struct{ *MapDataProvider[any] }{})
	assert.False(t, ok, "a provider that embeds one of ours may override GetByField")
}

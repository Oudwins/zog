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

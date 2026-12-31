package internals

import (
	"fmt"
	"iter"
	"maps"
	"reflect"
	"strings"

	zconst "github.com/Oudwins/zog/zconst"
)

func GetKeyFromField(field reflect.StructField, fallback string, tag *string) string {
	if tag != nil {
		fieldTag, ok := field.Tag.Lookup(*tag)
		if ok {
			name, _, _ := strings.Cut(fieldTag, ",")
			if name != "" {
				return name
			}
		}
	}
	fieldTag, ok := field.Tag.Lookup(zconst.ZogTag)
	if ok && fieldTag != "" {
		return fieldTag
	}
	return fallback
}

// This is used for parsing structs & maps
type DataProvider interface {
	Get(key string) any
	GetByField(field reflect.StructField, fallback string) (any, string)
	GetNestedProvider(key string) DataProvider
	GetUnderlying() any // returns the underlying value the dp is wrapping
	// Len and Keys describe the input keys of map-like data. Providers that do not wrap map-like data report none
	Len() int
	Keys() iter.Seq[string]
}

// Keys implementation for providers that do not wrap map-like data
func NoKeys(yield func(string) bool) {}

// checks that we implement the interface
var _ DataProvider = &MapDataProvider[string]{}
var _ DataProvider = &StructDataProvider{}

type StructDataProvider struct {
	value reflect.Value
	tag   *string
}

func (s *StructDataProvider) Get(key string) any {
	meta, ok := s.value.Type().FieldByName(key)
	if !ok || !meta.IsExported() {
		return nil
	}
	// Errors when the field is promoted from a nil embedded pointer
	field, err := s.value.FieldByIndexErr(meta.Index)
	if err != nil {
		return nil
	}
	return field.Interface()
}

func (s *StructDataProvider) GetByField(field reflect.StructField, fallback string) (any, string) {
	key := GetKeyFromField(field, fallback, s.tag)
	return s.Get(key), key
}

func (s *StructDataProvider) GetNestedProvider(key string) DataProvider {
	dataProvider, _ := TryNewAnyDataProvider(s.Get(key))
	return dataProvider
}

func (s *StructDataProvider) GetUnderlying() any {
	return s.value.Interface()
}

func (s *StructDataProvider) Len() int {
	return 0
}

func (s *StructDataProvider) Keys() iter.Seq[string] {
	return NoKeys
}

type MapDataProvider[T any] struct {
	M   map[string]T
	tag *string
}

func (m *MapDataProvider[T]) Get(key string) any {
	v, ok := m.M[key]
	if !ok {
		return nil
	}
	return v
}

// returns value + key used
func (m *MapDataProvider[T]) GetByField(field reflect.StructField, fallback string) (any, string) {
	key := GetKeyFromField(field, fallback, m.tag)
	return m.Get(key), key
}

func (m *MapDataProvider[T]) GetNestedProvider(key string) DataProvider {
	dataProvider, _ := TryNewAnyDataProvider(m.M[key])
	return dataProvider
}

func (m *MapDataProvider[T]) GetUnderlying() any {
	return m.M
}

func (m *MapDataProvider[T]) Len() int {
	return len(m.M)
}

func (m *MapDataProvider[T]) Keys() iter.Seq[string] {
	return maps.Keys(m.M)
}

func NewMapDataProvider[T any](m map[string]T, tag *string) DataProvider {
	if len(m) == 0 {
		return &EmptyDataProvider{tag: tag}
	}
	return &MapDataProvider[T]{
		M:   m,
		tag: tag,
	}
}

func NewSafeMapDataProvider[T any](m map[string]T) DataProvider {
	if len(m) == 0 {
		return &EmptyDataProvider{}
	}
	return NewMapDataProvider(m, nil)
}

type EmptyDataProvider struct {
	Underlying any
	tag        *string
}

func (e *EmptyDataProvider) Get(key string) any {
	return nil
}

func (e *EmptyDataProvider) GetByField(field reflect.StructField, fallback string) (any, string) {
	return nil, GetKeyFromField(field, fallback, e.tag)
}

func (e *EmptyDataProvider) GetNestedProvider(key string) DataProvider {
	return nil
}

func (e *EmptyDataProvider) GetUnderlying() any {
	return e.Underlying
}

func (e *EmptyDataProvider) Len() int {
	return 0
}

func (e *EmptyDataProvider) Keys() iter.Seq[string] {
	return NoKeys
}

// FieldTagger is implemented by providers whose GetByField does nothing more than Get(GetKeyFromField(field, fallback, tag)).
// It lets struct schemas work out the keys once. Only implement it on types that other packages cannot embed, because
// a type that embeds a FieldTagger and overrides GetByField would have its override skipped.
type FieldTagger interface {
	FieldTag() *string
}

// ProviderTag returns the tag a provider reads keys from. It is false if only GetByField knows the key of a field.
func ProviderTag(dp DataProvider) (string, bool) {
	var tag *string
	switch d := dp.(type) {
	case *MapDataProvider[any]:
		tag = d.tag
	case *MapDataProvider[string]:
		tag = d.tag
	case *EmptyDataProvider:
		tag = d.tag
	case *StructDataProvider:
		tag = d.tag
	case FieldTagger:
		tag = d.FieldTag()
	default:
		return "", false
	}
	if tag == nil {
		return "", true
	}
	return *tag, true
}

func TryNewAnyDataProvider(val any) (DataProvider, error) {
	dp, ok := val.(DataProvider)
	if ok {
		return dp, nil
	}
	if val == nil {
		return &EmptyDataProvider{Underlying: val}, nil
	}
	x := reflect.ValueOf(val)
	switch x.Kind() {
	case reflect.Map:
		keyTyp := x.Type().Key()

		if keyTyp.Kind() != reflect.String {
			return &EmptyDataProvider{Underlying: val}, fmt.Errorf("could not convert map[%s]any to a data provider", keyTyp.String())
		}

		valTyp := x.Type().Elem()

		switch valTyp.Kind() { // TODO: add more types
		case reflect.String:
			return NewSafeMapDataProvider(x.Interface().(map[string]string)), nil
		case reflect.Int:
			return NewSafeMapDataProvider(x.Interface().(map[string]int)), nil
		case reflect.Float64:
			return NewSafeMapDataProvider(x.Interface().(map[string]float64)), nil
		case reflect.Bool:
			return NewSafeMapDataProvider(x.Interface().(map[string]bool)), nil
		case reflect.Interface:
			return NewSafeMapDataProvider(x.Interface().(map[string]any)), nil
		default:
			return &EmptyDataProvider{Underlying: val}, fmt.Errorf("could not convert map[string]%s to a data provider", valTyp.String())
		}

	case reflect.Struct:
		return &StructDataProvider{value: x, tag: nil}, nil

	case reflect.Pointer:
		if x.IsNil() {
			return &EmptyDataProvider{}, nil
		}
		return TryNewAnyDataProvider(x.Elem().Interface())

	default:
		return &EmptyDataProvider{Underlying: val}, fmt.Errorf("could not convert type %s to a data provider. unsupported type", x.Kind().String())
	}
}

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
	if ok {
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
	// Tag returns the struct tag used to look up fields, nil if none. Data nested inside the provider inherits it
	Tag() *string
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
	field := s.value.FieldByName(key)
	if !field.IsValid() {
		return nil
	}
	return field.Interface()
}

func (s *StructDataProvider) GetByField(field reflect.StructField, fallback string) (any, string) {
	key := GetKeyFromField(field, fallback, s.tag)
	return s.Get(key), key
}

func (s *StructDataProvider) GetNestedProvider(key string) DataProvider {
	field := s.value.FieldByName(key)
	if !field.IsValid() {
		return nil
	}
	dataProvider, _ := TryNewAnyDataProvider(field.Interface(), s.tag)
	return dataProvider
}

func (s *StructDataProvider) GetUnderlying() any {
	return s.value.Interface()
}

func (s *StructDataProvider) Tag() *string {
	return s.tag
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
	dataProvider, _ := TryNewAnyDataProvider(m.M[key], m.tag)
	return dataProvider
}

func (m *MapDataProvider[T]) GetUnderlying() any {
	return m.M
}

func (m *MapDataProvider[T]) Tag() *string {
	return m.tag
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

func (e *EmptyDataProvider) Tag() *string {
	return e.tag
}

func (e *EmptyDataProvider) Len() int {
	return 0
}

func (e *EmptyDataProvider) Keys() iter.Seq[string] {
	return NoKeys
}

// KeyTracker wraps a DataProvider and counts how many fields found a value in the input.
// Two fields reading the same input key are counted twice, which can hide unknown keys
type KeyTracker struct {
	DataProvider
	Present int
}

func NewKeyTracker(dp DataProvider) *KeyTracker {
	t := KeyTrackerPool.Get().(*KeyTracker)
	t.DataProvider = dp
	t.Present = 0
	return t
}

func (t *KeyTracker) Free() {
	t.DataProvider = nil
	KeyTrackerPool.Put(t)
}

func (t *KeyTracker) GetByField(field reflect.StructField, fallback string) (any, string) {
	val, key := t.DataProvider.GetByField(field, fallback)
	if val != nil {
		t.Present++
	}
	return val, key
}

// Wraps val in a DataProvider. The tag is used for map and empty values. Existing providers keep their own and
// structs have none, since their keys are Go field names
func TryNewAnyDataProvider(val any, tag *string) (DataProvider, error) {
	dp, ok := val.(DataProvider)
	if ok {
		return dp, nil
	}
	if val == nil {
		return &EmptyDataProvider{Underlying: val, tag: tag}, nil
	}
	x := reflect.ValueOf(val)
	switch x.Kind() {
	case reflect.Map:
		keyTyp := x.Type().Key()

		if keyTyp.Kind() != reflect.String {
			return &EmptyDataProvider{Underlying: val, tag: tag}, fmt.Errorf("could not convert map[%s]any to a data provider", keyTyp.String())
		}

		valTyp := x.Type().Elem()

		switch valTyp.Kind() { // TODO: add more types
		case reflect.String:
			return NewMapDataProvider(x.Interface().(map[string]string), tag), nil
		case reflect.Int:
			return NewMapDataProvider(x.Interface().(map[string]int), tag), nil
		case reflect.Float64:
			return NewMapDataProvider(x.Interface().(map[string]float64), tag), nil
		case reflect.Bool:
			return NewMapDataProvider(x.Interface().(map[string]bool), tag), nil
		case reflect.Interface:
			return NewMapDataProvider(x.Interface().(map[string]any), tag), nil
		default:
			return &EmptyDataProvider{Underlying: val, tag: tag}, fmt.Errorf("could not convert map[string]%s to a data provider", valTyp.String())
		}

	case reflect.Struct:
		return &StructDataProvider{value: x, tag: nil}, nil

	case reflect.Pointer:
		if x.IsNil() {
			return &EmptyDataProvider{tag: tag}, nil
		}
		return TryNewAnyDataProvider(x.Elem().Interface(), tag)

	default:
		return &EmptyDataProvider{Underlying: val, tag: tag}, fmt.Errorf("could not convert type %s to a data provider. unsupported type", x.Kind().String())
	}
}

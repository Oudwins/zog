package zog

import (
	"cmp"
	"reflect"
	"slices"

	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/pkgs/internals/weakmap"
)

// ZShapeFor binds a typed shape to its destination model.
type ZShapeFor[T any] struct{}

// Struct builds a schema from a generated shape or a dynamic Shape.
func Struct[S any](shape interface{ buildStruct(any) S }) S {
	return shape.buildStruct(shape)
}

func (s Shape) buildStruct(_ any) *DynamicStructSchema {
	fields := make([]structField, 0, len(s))
	for name, schema := range s {
		fields = append(fields, structField{name: name, schema: schema})
	}
	// Map order is random
	slices.SortFunc(fields, func(a, b structField) int { return cmp.Compare(a.name, b.name) })
	return &DynamicStructSchema{fields: fields, plans: &structPlans{}}
}

func (ZShapeFor[T]) buildStruct(shape any) *StructSchema[T] {
	model := reflect.TypeFor[T]()
	v := reflect.Indirect(reflect.ValueOf(shape))
	if model.Kind() != reflect.Struct {
		p.Panicf(p.PanicInvalidStructShape, shape, model)
	}
	s := &StructSchema[T]{}
	s.model = model
	s.plans = &structPlans{}
	s.fields = make([]structField, 0, v.NumField())
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if f.Anonymous && f.Type == reflect.TypeFor[ZShapeFor[T]]() {
			continue
		}
		value := v.Field(i)
		if !f.IsExported() || (value.Kind() == reflect.Interface && value.IsNil()) {
			continue
		}
		meta, ok := model.FieldByName(f.Name)
		schema, valid := value.Interface().(ZogSchema)
		// Users can wrap a schema in their own struct, which is never nil.
		rv := reflect.ValueOf(schema)
		if !ok || !valid || !meta.IsExported() || (rv.Kind() == reflect.Pointer && rv.IsNil()) {
			p.Panicf(p.PanicInvalidShapeField, f.Name, model, f.Type)
		}
		s.fields = append(s.fields, structField{name: f.Name, meta: &meta, schema: schema})
	}
	return s
}

// StructSchema parses and validates a single model type.
type StructSchema[T any] struct{ structBase }

// Keep the shared executor private so callers cannot bypass the typed methods.
type structBase = DynamicStructSchema

func (s *StructSchema[T]) metaRef() weakmap.Ref {
	return weakmap.NewRef(s)
}

func (s *StructSchema[T]) Parse(input any, dst *T, opts ...ExecOption) ZogIssueList {
	return s.structBase.Parse(input, dst, opts...)
}

func (s *StructSchema[T]) Validate(dst *T, opts ...ExecOption) ZogIssueList {
	return s.structBase.Validate(dst, opts...)
}

func (s *StructSchema[T]) Strict(opts ...TestOption) *StructSchema[T] {
	s.structBase.Strict(opts...)
	return s
}

func (s *StructSchema[T]) Transform(fn Transform[*T]) *StructSchema[T] {
	s.processors = append(s.processors, adaptTransform(fn))
	return s
}

func (s *StructSchema[T]) Test(t Test[*T]) *StructSchema[T] {
	s.processors = append(s.processors, adaptTest(t))
	return s
}

func (s *StructSchema[T]) TestFunc(fn BoolTFunc[*T], opts ...TestOption) *StructSchema[T] {
	return s.Test(TestFunc("", fn, opts...))
}

// Deprecated: struct fields control presence.
func (s *StructSchema[T]) Required(...TestOption) *StructSchema[T] { return s }

// Deprecated: struct fields control presence.
func (s *StructSchema[T]) Optional() *StructSchema[T] { return s }

func (s *StructSchema[T]) Pick(keys ...any) *StructSchema[T] {
	return &StructSchema[T]{*s.structBase.Pick(keys...)}
}

func (s *StructSchema[T]) Omit(keys ...any) *StructSchema[T] {
	return &StructSchema[T]{*s.structBase.Omit(keys...)}
}

func (s *StructSchema[T]) Extend(shape interface{ buildStruct(any) *StructSchema[T] }) *StructSchema[T] {
	extra := Struct(shape)
	out := s.cloneShallow()
	out.addFields(&extra.structBase)
	return &StructSchema[T]{*out}
}

func (s *StructSchema[T]) Merge(other *StructSchema[T], others ...*StructSchema[T]) *StructSchema[T] {
	rest := make([]*DynamicStructSchema, len(others))
	for i, o := range others {
		rest[i] = &o.structBase
	}
	return &StructSchema[T]{*s.structBase.Merge(&other.structBase, rest...)}
}

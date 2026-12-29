package zog

import (
	"time"

	"github.com/Oudwins/zog/pkgs/internals/weakmap"
)

// SchemaFor is a schema that produces T. Its marker preserves the destination
// through containers and wrappers.
type SchemaFor[T any] interface {
	ZogSchema
	schemaType(*T)
}

// Group returns schemas with the same destination type in the order supplied.
func Group[T any](schemas ...SchemaFor[T]) []SchemaFor[T] {
	return schemas
}

// Dynamic schemas can still be wrapped, but cannot satisfy a typed field.
type dynamic struct{}

func (*StructSchema[T]) schemaType(*T)           {}
func (*DynamicStructSchema) schemaType(*dynamic) {}
func (*StringSchema[T]) schemaType(*T)           {}
func (*NumberSchema[T]) schemaType(*T)           {}
func (*BoolSchema[T]) schemaType(*T)             {}
func (*TimeSchema) schemaType(*time.Time)        {}
func (*AnySchema) schemaType(*any)               {}
func (*Custom[T]) schemaType(*T)                 {}
func (*BoxedSchema[B, T]) schemaType(*B)         {}
func (*PreprocessSchema[F, T]) schemaType(*T)    {}
func (*MapSchema[K, V]) schemaType(*map[K]V)     {}
func (*PointerSchema[T]) schemaType(**T)         {}
func (*SliceSchema[T]) schemaType(*[]T)          {}
func (*CustomSchema) schemaType(*dynamic)        {}
func (*DynamicUnionSchema) schemaType(*dynamic)  {}
func (*lazySchema) schemaType(*dynamic)          {}

// Bind supplies a destination for a dynamic schema used inside a typed
// container or wrapper. Its fields are still checked at runtime.
func Bind[T any](s SchemaFor[dynamic]) SchemaFor[T] {
	return &boundSchema[T]{s}
}

type boundSchema[T any] struct{ ZogSchema }

func (*boundSchema[T]) schemaType(*T) {}

func (s *boundSchema[T]) metaRef() weakmap.Ref { return weakmap.NewRef(s) }

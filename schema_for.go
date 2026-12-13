package zog

import "time"

// SchemaFor is a schema that produces T. Its marker preserves the destination
// through containers even when their standalone execution API is dynamic.
type SchemaFor[T any] interface {
	ZogSchema
	schemaType(*T)
}

// Dynamic schemas can still be wrapped, but cannot satisfy a typed field.
type dynamic struct{}

func (*StructSchema[T]) schemaType(*T)          {}
func (*StructMapSchema) schemaType(*dynamic)    {}
func (*StringSchema[T]) schemaType(*T)          {}
func (*NumberSchema[T]) schemaType(*T)          {}
func (*BoolSchema[T]) schemaType(*T)            {}
func (*TimeSchema) schemaType(*time.Time)       {}
func (*AnySchema) schemaType(*any)              {}
func (*Custom[T]) schemaType(*T)                {}
func (*BoxedSchema[B, T]) schemaType(*B)        {}
func (*PreprocessSchema[F, T]) schemaType(*T)   {}
func (*MapSchema[K, V]) schemaType(*map[K]V)    {}
func (*TypedPointerSchema[T]) schemaType(**T)   {}
func (*SliceSchema[T]) schemaType(*[]T)         {}
func (*CustomSchema) schemaType(*dynamic)       {}
func (*DynamicUnionSchema) schemaType(*dynamic) {}
func (*lazySchema) schemaType(*dynamic)         {}

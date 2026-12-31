package internals

import "fmt"

const (
	PanicTypeCastCoercer    = "Zog Panic: Type Cast Error\n Current context: %s\n Expected coercer return value to correspond with type defined in schema. But it does not. Expected type: *%T, got: %T\nFor more information see: https://zog.dev/panics#type-cast-errors"
	PanicInvalidStructShape = "Zog Panic: Invalid Struct Shape\n Expected the model of %T to be a struct. Got: %s\nFor more information see: https://zog.dev/panics#schema-definition-errors"
	PanicInvalidShapeField  = "Zog Panic: Invalid Shape Field\n Expected shape field %s to hold a non-nil schema and match an exported field of %s. Field type: %s\nFor more information see: https://zog.dev/panics#schema-definition-errors"
	PanicEmptyUnion         = "Zog Panic: Schema Definition Error\n A union must have at least one schema\nFor more information see: https://zog.dev/philosophy/panics#schema-definition-errors"
	PanicMetaIDType         = "Zog Panic: Schema Definition Error\n Schema metadata id must be a string, got: %T\nFor more information see: https://zog.dev/panics#schema-definition-errors"
	PanicMetaDuplicateID    = "Zog Panic: Schema Definition Error\n Schema metadata id %q is already registered to another schema in this registry\nFor more information see: https://zog.dev/panics#schema-definition-errors"
)

func Panicf(format string, args ...any) {
	panic(fmt.Sprintf(format, args...))
}

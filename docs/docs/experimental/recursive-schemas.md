---
sidebar_position: 3
---

# Recursive Schemas

> **⚠️ Experimental API**: This feature is experimental and subject to breaking changes. Use with caution.

Define schemas that reference themselves recursively, enabling validation of recursive data structures like linked lists, trees, and nested hierarchies.

## Overview

Recursive schemas solve the problem of defining schemas for data structures that contain references to themselves. Without recursive schemas, you cannot define a schema for a struct that contains a field of its own type.

## Typed shapes

Use `z.StructSelf[Node]` to refer to a [typed struct schema](/reference#structs) inside its own definition. Go infers the model and the concrete schema from the callback.

```go
type Node struct {
    Value int
    Next  *Node
}

type NodeShape struct {
    z.For[Node]
    Value z.SchemaFor[int]
    Next  z.SchemaFor[*Node]
}

var nodeSchema = z.EXPERIMENTAL_RECURSIVE(func(self z.StructSelf[Node]) *z.StructSchema[Node] {
    return z.Struct(NodeShape{Value: z.Int().Required(), Next: z.Ptr(self())})
})
```

`self()` carries the `Node` destination through `z.Ptr` and `z.Slice`. Both `nodeSchema.Parse(input, &node)` and `nodeSchema.Validate(&node)` take a `*Node`.

To change the rules for a child, pass an updater to `self`. It receives the concrete schema, so methods like `Strict` are available. Copy it before changing the rules to keep the root unchanged.

```go
child := self(func(s *z.StructSchema[Node]) *z.StructSchema[Node] {
    c := *s
    return c.Strict()
})
```

## Typed unions

`z.EXPERIMENTAL_UNION(z.Int().LT(0), z.Int().GT(10))` infers `*z.UnionSchema[int]`. Each branch must produce the same Go type. Use `z.UnionSelf[Node]` when a child can match any branch of the union.

```go
var nodeOrLink = z.EXPERIMENTAL_RECURSIVE(func(self z.UnionSelf[Node]) *z.UnionSchema[Node] {
    return z.EXPERIMENTAL_UNION(
        z.Struct(NodeShape{Value: z.Int().Required()}).Strict(),
        z.Struct(NodeShape{Next: z.Ptr(self()).NotNil()}).Strict(),
    )
})
```

For other typed roots, use `z.Self[T, S]` with the destination type `T` and the concrete schema type `S`. A pointer root uses `z.Self[*Node, *z.TypedPointerSchema[Node]]`.

## Dynamic shapes

Use `z.EXPERIMENTAL_UNION_DYNAMIC([]z.ZogSchema{z.String(), z.Int()})` for branches with different destinations. This is also the migration path for existing unions that take a `[]z.ZogSchema` and schema options.

Use `EXPERIMENTAL_RECURSIVE` to create a recursive schema:

```go
import z "github.com/Oudwins/zog"

type Node struct {
    Value int
    Self  *Node
}

var nodeSchema = z.EXPERIMENTAL_RECURSIVE(func(self z.RecursiveSchema[*z.PointerSchema]) *z.PointerSchema {
    return z.Ptr(z.Struct(z.Shape{
        "value": z.Int().Required(),
        "self":  self(),
    }))
})
```

The `self` parameter is a function that returns a schema representing the recursive type. Call `self()` wherever you need the recursive reference.

### Updating Recursive Schemas

You can modify the recursive schema using updater functions. This is mostly intended to be used to clone a schema and apply additional constraints to it. If you make changes to the schema without cloning it you can land on undefined behavior land. Which maybe means this API should change and clone automatically for you.

```go
var nodeSchema = z.EXPERIMENTAL_RECURSIVE(func(self z.RecursiveSchema[*z.PointerSchema]) *z.PointerSchema {
    return z.Ptr(z.Struct(z.Shape{
        "value": z.Int().Required(),
        "self": self(func(original *z.PointerSchema) *z.PointerSchema {
            // Modify the original schema
            return original
        }),
    }))
})
```

## Important Notes

- **Experimental**: API may change in future versions
- **Lazy Initialization**: The recursive schema is only materialized when first accessed, so first call will be slightly slower
- **Thread-Safe**: Safe for concurrent use across multiple goroutines
- **Type Safety**: Ensure your Go struct matches the schema structure
- **Nil Handling**: Recursive references can be `nil` (use `z.Ptr()` for optional fields)

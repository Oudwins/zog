---
sidebar_position: 3
---

# Recursive Schemas

> **⚠️ Experimental API**: This feature is experimental and subject to breaking changes. Use with caution.

Define schemas that reference themselves recursively, enabling validation of recursive data structures like linked lists, trees, and nested hierarchies.

## Overview

Recursive schemas solve the problem of defining schemas for data structures that contain references to themselves. Without recursive schemas, you cannot define a schema for a struct that contains a field of its own type.

## Generated shapes

Generate `NodeShape` with `go generate ./...`. Use `z.StructSelf[Node]` to refer to a [typed struct schema](/reference#structs) inside its own definition. Go infers the model and the concrete schema from the callback.

```go
//go:generate go run github.com/Oudwins/zog/cmd/gen/shapes
type Node struct {
    Value int
    Next  *Node
}

var nodeSchema = z.EXPERIMENTAL_RECURSIVE(func(self z.StructSelf[Node]) *z.StructSchema[Node] {
    return z.Struct(NodeShape{Value: z.Int().Required(), Next: z.Ptr(self())})
})
```

`self()` carries the `Node` destination through `z.Ptr` and `z.Slice`. Both `nodeSchema.Parse(input, &node)` and `nodeSchema.Validate(&node)` take a `*Node`.

To change the rules for a child, pass an updater to `self`. It receives the concrete schema, so methods like `Strict` are available. A shallow copy is enough to set `Strict` on the child alone. It still shares nested schemas and may share the backing array for rules. Use `Extend` to copy a struct schema before appending tests or transforms.

```go
child := self(func(s *z.StructSchema[Node]) *z.StructSchema[Node] {
    c := *s
    return c.Strict()
})
```

With a typed `self`, both `self()` and `self(updater)` return a `*z.LazySchema[Node]`. You can save the reference and call `child.Parse(input, &node)` or `child.Validate(&node)` directly **after the builder returns**. The first use runs the updater once. Later calls reuse the same schema.

## Typed unions

Use `z.Group` to collect branches that share a destination type. Go infers `[]z.SchemaFor[int]` from the two integer schemas below. You can also pass a slice of that type directly to `z.EXPERIMENTAL_UNION`.

```go
func outsideRange(opts ...z.SchemaOption) *z.UnionSchema[int] {
    return z.EXPERIMENTAL_UNION(z.Group(
        z.Int().LT(0),
        z.Int().GT(10),
    ), opts...)
}
```

Options apply to the union when it is built. Configure coercion on individual branches.

Typed and dynamic unions need at least one branch. Creating one with an empty slice [panics](../philosophy/panics.md#schema-definition-errors).

Use `z.UnionSelf[Node]` when a child can match any branch of the union.

```go
var nodeOrLink = z.EXPERIMENTAL_RECURSIVE(func(self z.UnionSelf[Node]) *z.UnionSchema[Node] {
    return z.EXPERIMENTAL_UNION(z.Group(
        z.Struct(NodeShape{Value: z.Int().Required()}).Strict(),
        z.Struct(NodeShape{Next: z.Ptr(self()).NotNil()}).Strict(),
    ))
})
```

For other typed roots, use `z.Self[T, S]` with the destination type `T` and the concrete schema type `S`. A pointer root uses `z.Self[*Node, *z.PointerSchema[Node]]`.

## Dynamic shapes

Use `z.EXPERIMENTAL_UNION_DYNAMIC([]z.ZogSchema{z.String(), z.Int()})` for branches with different destinations. You can pass schema options after the slice here too.

For a dynamic shape inside a pointer root, use `z.Bind[Node]` to supply the missing model type.

```go
import z "github.com/Oudwins/zog"

type Node struct {
    Value int
    Self  *Node
}

var nodeSchema = z.EXPERIMENTAL_RECURSIVE(func(self z.RecursiveSchema[*z.PointerSchema[Node]]) *z.PointerSchema[Node] {
    return z.Ptr(z.Bind[Node](z.Struct(z.Shape{
        "value": z.Int().Required(),
        "self":  self(),
    })))
})
```

The `self` parameter is a function that returns a schema representing the recursive type. Call `self()` wherever you need the recursive reference.

### Updating Recursive Schemas

An updater receives the original schema. To change it for a child only, return a separate schema.

```go
var nodeSchema = z.EXPERIMENTAL_RECURSIVE(func(self z.RecursiveSchema[*z.PointerSchema[Node]]) *z.PointerSchema[Node] {
    return z.Ptr(z.Bind[Node](z.Struct(z.Shape{
        "value": z.Int().Required(),
        "self": self(func(original *z.PointerSchema[Node]) *z.PointerSchema[Node] {
            return z.Ptr(z.Bind[Node](z.Struct(z.Shape{"value": z.Int().GT(0).Required()})))
        }),
    })))
})
```

## Important Notes

- **Experimental**: API may change in future versions
- **Lazy Initialization**: The recursive schema is only materialized when first accessed, so first call will be slightly slower
- **Thread-Safe**: Safe for concurrent use across multiple goroutines
- **Type Safety**: Ensure your Go struct matches the schema structure
- **Nil Handling**: Recursive references can be `nil` (use `z.Ptr()` for optional fields)

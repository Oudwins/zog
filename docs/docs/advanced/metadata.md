---
sidebar_position: 22
---

# Metadata

You can attach metadata to any schema, such as a description, a title or your own keys. This is useful for documentation, code generation and form rendering. Metadata is never read by `Parse` or `Validate`, so it has no effect on performance.

Metadata lives in a **registry**. By default it is stored in `z.GlobalMetaRegistry`.

```go
var Email = z.String().Email().
	Describe("The user's login email").
	Meta(zconst.MetaKeyTitle, "Email").
	MetaFunc(func() z.SchemaMetadata {
		return z.SchemaMetadata{zconst.MetaKeyExamples: []string{"jane@example.com"}}
	})

Email.GetMeta() // map[description:The user's login email examples:[jane@example.com] title:Email]
```

## Methods

Every schema has these methods:

```go
schema.Meta(key, value)         // sets one key in GlobalMetaRegistry
schema.MetaFunc(fn)             // merges the map returned by fn into GlobalMetaRegistry
schema.Describe(description)    // shorthand for schema.Meta(zconst.MetaKeyDescription, description)
schema.GetMeta()                // returns a copy of the schema's metadata from GlobalMetaRegistry, or nil
schema.Registry(r, key, value)  // sets one key in a custom registry
schema.RegistryFunc(fn)         // fn returns a registry and a map to merge into it
```

Metadata is merged: setting a key keeps the other keys and replaces only that key.

Zog ships these standard keys in `zconst`: `MetaKeyID`, `MetaKeyTitle`, `MetaKeyDescription`, `MetaKeyDeprecated` and `MetaKeyExamples`. You can use any other string as a key.

:::warning
Like all Zog schema methods, the metadata methods modify the schema they are called on. Metadata belongs to the schema value, so if you reuse one schema in several places, every place shares the same metadata. Use [`Clone`](/reference#cloning-schemas) if you need different metadata.
:::

## Cloning

`schema.Clone()` copies the metadata in `z.GlobalMetaRegistry` to the clone. Later changes to the metadata of one schema do not affect the other. Two things are not copied:

- `zconst.MetaKeyID`, because an id can only belong to one schema.
- Metadata in your own registries. Copy it with `r.Add(clone, r.Get(schema))`, after removing the id if there is one.

## Registries

Use your own registry to keep metadata separate from `GlobalMetaRegistry`, for example metadata that is only needed by one code generator.

```go
var docs = z.NewMetaRegistry()

var Name = z.String().Registry(docs, zconst.MetaKeyDescription, "The user's name")

docs.Get(Name)                  // map[description:The user's name]
z.GlobalMetaRegistry.Get(Name)  // nil
```

A registry has these methods:

```go
r.Add(schema, metadata) // merges metadata into the schema's metadata
r.Get(schema)           // returns a copy of the schema's metadata, or nil
r.Has(schema)           // reports whether the schema has metadata
r.Remove(schema)        // removes the schema's metadata
r.Clear()               // removes all metadata
r.GetByID(id)           // returns the schema registered with this zconst.MetaKeyID, or nil
```

Registries are safe for concurrent use. If you embed a zog schema in your own type, both share the same metadata. You can implement the `z.ZogMetaRegistry` interface to store metadata somewhere else.

### IDs

Setting `zconst.MetaKeyID` registers the schema under that id, so you can look it up with `r.GetByID(id)`. An id must be a string and can only belong to one schema per registry. Breaking either rule is a [schema definition error](../philosophy/panics.md#schema-definition-errors) and panics.

### Memory

The default registry does not keep schemas alive. When a schema is garbage-collected its metadata is removed. Schemas registered with an id are kept alive so `GetByID` can return them. So are schemas referenced from metadata values in the same registry.

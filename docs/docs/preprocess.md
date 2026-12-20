---
sidebar_position: 4
toc_min_heading_level: 2
toc_max_heading_level: 4
---

# Preprocess

Use `z.Preprocess` to convert input before the inner schema runs. The callback must return the inner schema's destination type. Go infers the input and output types from the callback and checks them against the schema.

```go
emails := z.Preprocess(func(data string, ctx z.Ctx) ([]string, error) {
    return strings.Split(data, ","), nil
}, z.Slice(z.String().Trim().Email()))

var dst []string
issues := emails.Parse("a@example.com,b@example.com", &dst)
```

`Parse` passes the input to the callback. `Validate` passes the destination pointer, including when the callback accepts `any`. If the callback cannot accept that pointer, validation returns a type issue. The email example above is for parsing because its callback takes a `string` and validation supplies a `*[]string`.

For validation, use a callback that accepts a pointer to the destination type.

```go
name := z.Preprocess(func(data *string, ctx z.Ctx) (string, error) {
    return strings.TrimSpace(*data), nil
}, z.String().Required())

value := "  Ada  "
issues := name.Validate(&value) // value is "Ada"
```

Keep callbacks pure. Returning large values by value can copy them.

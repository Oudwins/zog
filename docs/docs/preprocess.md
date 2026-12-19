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

`Parse` passes the input to the callback. `Validate` starts with a value of the destination type. It passes the destination pointer if the callback accepts it, including callbacks taking `any`. Otherwise it passes the value if compatible. A callback that accepts neither returns a type issue during validation. The email example converts a string to a slice, so use it for parsing.

For a schema that supports both operations, use a callback that can process the destination too.

```go
name := z.Preprocess(func(data string, ctx z.Ctx) (string, error) {
    return strings.TrimSpace(data), nil
}, z.String().Required())

value := "  Ada  "
issues := name.Validate(&value) // value is "Ada"
```

Keep callbacks pure. Returning large values by value can copy them.

---
sidebar_position: 5
toc_min_heading_level: 2
toc_max_heading_level: 4
---

# Custom Tests

> Please read the [Anatomy of a Schema](/core-concepts/anatomy-of-schema) page before continuing.

## Simple Custom Tests - Aka Zod's `refine`

All schemas contain the `TestFunc()` method which can be used to create a simple custom test in a similar way to Zod's `refine` method. The `TestFunc()` method takes a `ValidateFunc` as an argument. This is a function that takes the data as input and returns a boolean indicating if it is valid or not. If you return `false` from the function Zog will create a [ZogIssue](/errors). For example:

```go
z.String().TestFunc(func(data *string, ctx z.Ctx) bool { // notice that here Zog already knows you need to pass a *string to the test.
	return *data == "test"
})
```

Typed structs, slices and maps pass a pointer to the destination into `TestFunc`, `Test` and `Transform`. Go checks the callback type when you build the schema. With a [typed shape](/reference#structs), you can access the fields directly.

```go
user := z.Struct(UserShape{Name: z.String()}).
    Transform(func(u *User, ctx z.Ctx) error {
        u.Name = strings.TrimSpace(u.Name)
        return nil
    }).
    TestFunc(func(u *User, ctx z.Ctx) bool {
        return u.Name != ""
    }, z.Message("Enter a name"))

users := z.Slice(user).TestFunc(func(values *[]User, ctx z.Ctx) bool {
    return len(*values) <= 10
})

scores := z.EXPERIMENTAL_MAP(z.String(), z.Int()).
    TestFunc(func(values *map[string]int, ctx z.Ctx) bool {
        return (*values)["total"] >= 0
    })
```

A dynamic struct built with `z.Struct(z.Shape{...})` still passes the destination pointer as `any`. When wrapping a dynamic child in a typed container, supply its type first, for example `z.Slice(z.Bind[User](legacyUser))`.

> **Pro tip**
> It is very likely that you may want to set custom messages or paths, you can do that like with any other tests with `TestOptions`. For more on this checkout the [Anatomy of a Schema](/core-concepts/anatomy-of-schema#test-options) page.

## Complex Custom Tests - Aka Zod's `superRefine`

For complex tests you can use the `schema.TestFunc()` method but it is recommended that you use the `schema.Test()` method as it provides more flexibility. Use the [zog context](/advanced/context) for this—here's an example that executes a DB call to verify a user's session:

```go
sessionSchema := z.String().Test(z.Test{
  Func: func (val any, ctx z.Ctx) {
    session := val.(string)
    if !sessionStore.IsValid(session) {
      // This ctx.Issue() is a shortcut to creating Zog issues that are aware of the current schema context. Basically this means that it will prefil some data like the path, value, etc. for you.
      ctx.AddIssue(ctx.Issue().SetMessage("Invalid session"))
      return
    }
    if sessionStore.HasExpired(session) {
      // But you can also just use the normal z.Issue{} struct if you want to.
      ctx.AddIssue(z.Issue{
        Message: "Session expired",
        Path: "session",
        Value: val,
      })
      return
    }
    if sessionStore.IsRevoked(session) {
      ctx.AddIssue(ctx.Issue().SetMessage("Session revoked"))
      return
    }
    // etc
  }
})
```

## Making Reusable Tests

Use the public types `z.BoolTFunc[*T]`, `z.Test[*T]` and `z.Transform[*T]` for reusable callbacks on a schema with destination `T`. A dynamic struct uses `any` for the destination pointer.

```go
var enabled z.BoolTFunc[*bool] = func(v *bool, _ z.Ctx) bool { return *v }
var flag = z.Bool().Test(z.TestFunc("enabled", enabled))

var trim z.Transform[*string] = func(v *string, _ z.Ctx) error {
    *v = strings.TrimSpace(*v)
    return nil
}
var name = z.String().Transform(trim)
```

You can also return a reusable test from a function.

```go
func HasName(opts ...z.TestOption) z.Test[*User] {
    return z.TestFunc("has_name", func(user *User, ctx z.Ctx) bool {
        return user.Name != ""
    }, opts...)
}

var user = z.Struct(UserShape{Name: z.String()}).
    Test(HasName(z.Message("Enter a name")))
```

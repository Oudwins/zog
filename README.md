<div align="center">
    <br />
    <a href="https://github.com/Oudwins/zog">
     <img src="https://raw.githubusercontent.com/Oudwins/zog/master/assets/zog-banner.png" alt="Zog, a Zod-like schema parser & validator" />
    </a>
</div>

# ZOG - A Zod & Yup like Schema Parser & Validator for GO

[![Coverage Status](https://coveralls.io/repos/github/Oudwins/zog/badge.svg?branch=master)](https://coveralls.io/github/Oudwins/zog?branch=master)
[![Go Report Card](https://goreportcard.com/badge/Oudwins/zog)](https://goreportcard.com/report/github.com/Oudwins/zog)
[![GitHub tag](https://img.shields.io/github/tag/Oudwins/zog?include_prereleases=&sort=semver&color=blue)](https://github.com/Oudwins/zog/releases/)
<a href="https://pkg.go.dev/github.com/Oudwins/zog"><img src="https://pkg.go.dev/badge/github.com//github.com/Oudwins/tailwind-merge-go.svg" alt="Go Reference" /></a>
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)

[![Mentioned in Awesome Go](https://awesome.re/mentioned-badge.svg)](https://github.com/avelino/awesome-go)
[![Mentioned in Awesome Templ](https://awesome.re/mentioned-badge-flat.svg)](https://github.com/templ-go/awesome-templ)
[![stars - zog](https://img.shields.io/github/stars/Oudwins/zog?style=social)](https://github.com/Oudwins/zog)

[![view - Documentation](https://img.shields.io/badge/view-Documentation-blue?style=for-the-badge)](https://zog.dev)

Zog is a schema builder for runtime value parsing and validation. Define a schema, transform a value to match, assert the shape of an existing value, or both. Zog schemas are extremely expressive and allow modeling complex, interdependent validations, or value transformations.

Killer Features:

- Concise yet expressive schema interface, equipped to model simple to complex data models
- **[Zod](https://github.com/colinhacks/zod)-like API**, use method chaining to build schemas in a typesafe manner
- **Extensible**: add your own Tests and Schemas
- **Rich errors** with detailed context, make debugging a breeze
- **Fast**: Zog is one of the fastest Go validation libraries. We are just behind the goplayground/validator for most of the [govalidbench](https://github.com/Oudwins/govalidbench/tree/master) benchmarks.
- **Built-in coercion** support for most types
- Zero dependencies!
- **Four Helper Packages**
  - **zenv**: parse environment variables
  - **zhttp**: parse http forms & query params
  - **zjson**: parse json
  - **i18n**: Opinionated solution to good i18n zog errors
- **Agent skill**: So you can write as little boilerplate as possible yourself.

> **API Stability:**
>
> - I will consider the API stable when we reach v1.0.0
> - However, I believe very little API changes will happen from the current implementation. The APIs most likely to change are the **data providers** (please don't make your own if possible use the helpers whose APIs will not change meaningfully) and the z.Ctx most other APIs should remain the same. I could be wrong but I don't expect many breaking changes.
> - Although we want to keep breaking changes to a minimum, Zog is still in version 0 and will have breaking changes in the minor versions as per semver. So please be careful when upgrading minor versions.

## Introduction

#### **0. Read the docs at [zog.dev](https://zog.dev)**

Or don't, below is the quickstart guide


#### **Optional: Install the AI agent skill**

Zog includes an agent skill with usage guidance, common mistakes, and best practices. 
Install it via `npx skills add https://github.com/Oudwins/zog` or by copying it from the skills directory


#### **1 Install**

```bash
go get -tool github.com/Oudwins/zog/cmd/gen/shapes
```

On Go 1.23, follow the [setup for older versions](https://zog.dev/reference#structs) instead.


#### **2 Create a user schema and its struct**

```go
import (
	z "github.com/Oudwins/zog"
)

//go:generate go run github.com/Oudwins/zog/cmd/gen/shapes
type User struct {
    Name string `zog:"name" json:"name"`
    Age  int    `zog:"age" json:"age"`
}

var userSchema = z.Struct(UserShape{
    Name: z.String().Min(3, z.Message("Override default message")).Max(10),
    Age:  z.Int().GT(18),
})
```

Run `go generate ./...` to create `UserShape`. Commit the generated file and rerun the command when the model changes. Keep your validation rules in your own file. Go checks field names, validator types and the destination passed to `Parse` and `Validate`. The tags above let the input use lowercase keys.

For dynamic schemas, `z.Struct(z.Shape{"Name": z.String()})` still works without generation. See [typed struct shapes](https://zog.dev/reference#structs) for nested models and imports.

#### **3 Validate your schema**

**Using [schema.Parse()](https://zog.dev/core-concepts/parsing)**

```go
func main() {
	u := User{}
	m := map[string]string{
		"name": "Zog",
		"age":  "", // won't return an error because fields are optional by default
	}
	errs := userSchema.Parse(m, &u)
	if errs != nil {
		// handle errors -> see Errors section
	}
	// u.Name is "Zog"
	// note that this might look weird but we didn't say age was required so Zog just skipped the empty string and we are left with the uninitialized int
	// If we need 0 to be a valid value for age we can use a pointer to an int which will be nil if the value was not present in the input data
	// u.Age is 0
}
```

**Using [schema.Validate()](https://zog.dev/core-concepts/validate)**

```go
func main() {
	u := User{
		Name: "Zog",
		Age:  0, // wont return an error because fields are optional by default otherwise it will error
	}
	errs := userSchema.Validate(&u)
	if errs != nil {
		// handle errors -> see Errors section
	}
}
```

#### **4. Its easy to use with http & json**

The [zhttp package](https://zog.dev/packages/zhttp) has you covered for JSON, Forms and Query Params, just do:

```go
import (
	zhttp "github.com/Oudwins/zog/zhttp"
)

err := zhttp.HttpParser(userSchema).Parse(r, &user)
```

If you are receiving json some other way you can use the [zjson package](https://zog.dev/packages/zjson)

```go
import (
	zjson "github.com/Oudwins/zog/zjson"
)

data, issue := zjson.Decode(bytes.NewReader(jsonBytes))
if issue != nil {
	// invalid json, don't run the schema
	return
}
err := userSchema.Parse(data, &user)
```

#### **5. Or to validate your environment variables**

The [zenv package](https://zog.dev/packages/zenv) has you covered, just do:

```go
import (
	zenv "github.com/Oudwins/zog/zenv"
)

err := envSchema.Parse(zenv.NewDataProvider(), &envs)
```

#### **6. You can also parse individual fields**

```go
var t = time.Time
// All schemas now return ZogIssueList
errs := Time().Required().Parse("2020-01-01T00:00:00Z", &t)
```

#### **7 Transform Data without limits**

```go
var dest []string
schema := z.Preprocess(func(data any, ctx z.Ctx) ([]string, error) {
	s := data.(string) // don't do this, actually check the type
	return strings.Split(s, ","), nil
}, z.Slice(z.String().Trim().Email().Required()))
errs := schema.Parse("foo@bar.com,bar@foo.com", &dest) // dest = [foo@bar.com bar@foo.com]
```

## Roadmap

These are some of the things I want to add to zog before v1.0.0

- Support for schema.Clone()
- support for catch & default for structs & slices
- Struct generation from the schemas

## Acknowledgments

- Big thank you to @AlexanderArvidsson for being there to talk about architecture and design decisions. It helped a lot to have someone to bounce ideas off of
- Credit for all the inspiration goes to /colinhacks/zod & /jquense/yup
- Credit for the initial idea goes to anthony (@anthonyGG) -> /anthdm/superkit he made a hacky version of this idea that I used as a starting point, I was never happy with it so I inspired me to rewrite it from scratch. I owe him a lot
- Credit for the zod logo goes to /colinhacks/zod

## License

This project is licensed under the MIT License -
see the [LICENSE](LICENSE) file for details.

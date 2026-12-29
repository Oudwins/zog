---
sidebar_position: 2
hide_table_of_contents: false
toc_min_heading_level: 2
toc_max_heading_level: 4
---

# Getting Started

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
		for _, issue := range errs {
			fmt.Printf("%s: %s\n", issue.Path, issue.Message)
		}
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

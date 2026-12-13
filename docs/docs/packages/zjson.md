---
sidebar_position: 2
---

# zjson

A very small package for using Zog schemas to parse json into structs. It exports a single function `Decode` which takes in an `io.Reader` or an `io.ReaderCloser` and returns a data provider Zog can parse into a struct, or a `ZogIssue` if the json is invalid. This package is used by the `zhttp` package.

```go
import (
	"bytes"
	z "github.com/Oudwins/zog"
	"github.com/Oudwins/zog/parsers/zjson"
)

var userSchema = z.Struct(z.Shape{
	"name": z.String().Required(),
	"age":  z.Int().Required().GT(18),
})

type User struct {
	Name string
	Age  int
}

func ParseJson(json []byte) {
	var user User
	data, issue := zjson.Decode(bytes.NewReader(json))
	if issue != nil {
		// handle invalid json
		return
	}
	errs := userSchema.Parse(data, &user)

	if errs != nil {
		// handle errors
	}

	user.Name // defined
	user.Age  // defined
}
```

> **WARNING** The `zjson` package does NOT currently support parsing into any data type that is NOT a struct.

## Behaviour on unmarshal errors

If the json is not valid, `Decode` returns a `ZogIssue` with the `IssueCodeInvalidJSON` issue code and the original error in its `Err` field. Since the schema has not run yet, the issue has no message. If you want issues for invalid json formatted like any other issue, use the [zhttp package](https://zog.dev/packages/zhttp).

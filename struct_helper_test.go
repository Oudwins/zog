package zog

import (
	"testing"

	"github.com/Oudwins/zog/pkgs/internals/tutils"
	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

func TestStructMergeSimple(t *testing.T) {
	var nameSchema = Struct(Shape{
		"name": String().Contains("hello").Required(),
	})
	var ageSchema = Struct(Shape{
		"age": Int().GT(18).Required(),
	})
	var schema = nameSchema.Merge(ageSchema)

	type User struct {
		Name string
		Age  int
	}

	var o User
	errs := schema.Parse(map[string]any{"name": "hello", "age": 20}, &o)
	assert.Nil(t, errs)
	assert.Equal(t, o.Name, "hello")
	assert.Equal(t, o.Age, 20)
}

func TestStructMergeOverride(t *testing.T) {
	var nameSchema = Struct(Shape{
		"name": String().Contains("hello").Required(),
	})
	var ageSchema = Struct(Shape{
		"name": String().Contains("world").Required(),
	})
	var schema = nameSchema.Merge(ageSchema)

	type User struct {
		Name string
	}

	var o User
	errs := schema.Parse(map[string]any{"name": "world"}, &o)
	assert.Nil(t, errs)
	assert.Equal(t, o.Name, "world")
}

func TestStructMergeWithPostTransforms(t *testing.T) {
	type User struct {
		Name string
		Age  int
	}
	var nameSchema = Struct(Shape{
		"name": String().Contains("hello").Required(),
	}).Transform(func(data any, ctx Ctx) error {
		u := data.(*User)
		u.Name = u.Name + "_post"
		return nil
	})
	var ageSchema = Struct(Shape{
		"age": Int().GT(18).Required(),
	}).Transform(func(data any, ctx Ctx) error {
		u := data.(*User)
		u.Age = u.Age + 10
		return nil
	})
	var schema = nameSchema.Merge(ageSchema)

	var o User

	errs := schema.Parse(map[string]any{"name": "hello", "age": 20}, &o)
	assert.Nil(t, errs)
	assert.Equal(t, o.Name, "hello_post")
	assert.Equal(t, o.Age, 30)
}

func TestStructMergeMultiple(t *testing.T) {
	var nameSchema = Struct(Shape{
		"name": String().Contains("hello").Required(),
	})
	var ageSchema = Struct(Shape{
		"age": Int().GT(18).Required(),
	})
	var emailSchema = Struct(Shape{
		"email": String().Email().Required(),
	})
	var schema = nameSchema.Merge(ageSchema, emailSchema)

	type User struct {
		Name  string
		Age   int
		Email string
	}

	var o User
	errs := schema.Parse(map[string]any{"name": "hello", "age": 20, "email": "test@test.com"}, &o)
	assert.Nil(t, errs)
	assert.Equal(t, o.Name, "hello")
	assert.Equal(t, o.Age, 20)
	assert.Equal(t, o.Email, "test@test.com")
}

func TestStructPick(t *testing.T) {
	type User struct {
		Name  string
		Age   int
		Email string
	}

	var schema = Struct(Shape{
		"name":  String().Contains("hello").Required(),
		"age":   Int().GT(18).Required(),
		"email": String().Email().Required(),
	})

	pickedSchema := schema.Pick("name", map[string]bool{
		"email": true,
	})

	var o User
	errs := pickedSchema.Parse(map[string]any{
		"name":  "hello",
		"email": "test@test.com",
		"age":   20, // This should be ignored
	}, &o)

	assert.Nil(t, errs)
	assert.Equal(t, o.Name, "hello")
	assert.Equal(t, o.Email, "test@test.com")
	assert.Equal(t, o.Age, 0) // Age should be zero since it was not picked
}

func TestStructPickUnknownField(t *testing.T) {
	s := Struct(Shape{"Name": String().Required()})
	for _, key := range []any{"Nmae", map[string]bool{"Nmae": true, "Ignored": false}} {
		var dest struct{ Name string }
		issues := s.Pick("Name", key).Parse(map[string]any{"Name": "Ada"}, &dest)
		assert.Equal(t, "Ada", dest.Name)
		if assert.Len(t, issues, 1) {
			assert.Equal(t, zconst.IssueCodeMissingField, issues[0].Code)
		}
	}
}

func TestStructOmit(t *testing.T) {
	type User struct {
		Name  string
		Age   int
		Email string
	}

	var schema = Struct(Shape{
		"name":  String().Contains("hello").Required(),
		"age":   Int().GT(18).Required(),
		"email": String().Email().Required(),
	})

	omittedSchema := schema.Omit(map[string]bool{
		"age": true,
	})

	var o User
	errs := omittedSchema.Parse(map[string]any{
		"name":  "hello",
		"email": "test@test.com",
		"age":   20, // This should be ignored
	}, &o)

	assert.Nil(t, errs)
	assert.Equal(t, o.Name, "hello")
	assert.Equal(t, o.Email, "test@test.com")
	assert.Equal(t, o.Age, 0) // Age should be zero since it was omitted
}

func TestStructPickWithTransforms(t *testing.T) {
	type User struct {
		Name string
		Age  int
	}

	var schema = Struct(Shape{
		"name": String().Contains("hello").Required(),
		"age":  Int().GT(18).Required(),
	}).Transform(func(data any, ctx Ctx) error {
		u := data.(*User)
		u.Name = u.Name + "_post"
		return nil
	})

	pickedSchema := schema.Pick(map[string]bool{
		"name": true,
	})

	var o User
	errs := pickedSchema.Parse(map[string]any{
		"name": "hello",
		"age":  20, // This should be ignored
	}, &o)

	assert.Nil(t, errs)
	assert.Equal(t, o.Name, "hello_post") // Transform should still work
	assert.Equal(t, o.Age, 0)             // Age should be zero since it was not picked
}

func TestStructOmitWithTransforms(t *testing.T) {
	type User struct {
		Name string
		Age  int
	}

	var schema = Struct(Shape{
		"name": String().Contains("hello").Required(),
		"age":  Int().GT(18).Required(),
	}).Transform(func(data any, ctx Ctx) error {
		u := data.(*User)
		u.Name = u.Name + "_post"
		return nil
	})

	omittedSchema := schema.Omit(map[string]bool{
		"age": true,
	})

	var o User
	errs := omittedSchema.Parse(map[string]any{
		"name": "hello",
		"age":  20, // This should be ignored
	}, &o)

	assert.Nil(t, errs)
	assert.Equal(t, o.Name, "hello_post") // Transform should still work
	assert.Equal(t, o.Age, 0)             // Age should be zero since it was omitted
}

func TestStructPickIgnoresFalseKeys(t *testing.T) {
	type User struct {
		Name  string
		Age   int
		Email string
	}

	var schema = Struct(Shape{
		"name":  String().Contains("hello").Required(),
		"age":   Int().GT(18).Required(),
		"email": String().Email().Required(),
	})

	pickedSchema := schema.Pick(map[string]bool{
		"name":  true,
		"email": false, // Should be ignored (not picked)
		"age":   true,
	})

	var o User
	errs := pickedSchema.Parse(map[string]any{
		"name":  "hello",
		"age":   20,
		"email": "test@test.com", // Should be ignored since email was not picked
	}, &o)

	assert.Nil(t, errs)
	assert.Equal(t, o.Name, "hello")
	assert.Equal(t, o.Age, 20)
	assert.Equal(t, o.Email, "") // Email should be empty since it was not picked (false)
}

func TestStructOmitIgnoresFalseKeys(t *testing.T) {
	type User struct {
		Name  string
		Age   int
		Email string
	}

	var schema = Struct(Shape{
		"name":  String().Contains("hello").Required(),
		"age":   Int().GT(18).Required(),
		"email": String().Email().Required(),
	})

	omittedSchema := schema.Omit("age", map[string]bool{
		"email": false, // Should be ignored (not omitted)
	})

	var o User
	errs := omittedSchema.Parse(map[string]any{
		"name":  "hello",
		"email": "test@test.com", // Should still be processed since email omit was false
		"age":   20,              // Should be ignored since age was omitted
	}, &o)

	assert.Nil(t, errs)
	assert.Equal(t, o.Name, "hello")
	assert.Equal(t, o.Email, "test@test.com") // Email should be processed since omit was false
	assert.Equal(t, o.Age, 0)                 // Age should be zero since it was omitted
}

func TestStructExtend(t *testing.T) {

	type User struct {
		Name  string
		Age   int
		Email string
	}

	var schema = Struct(Shape{
		"name": String().Contains("hello").Required(),
	})

	extendedSchema := schema.Extend(Shape{
		"name": String().Contains("world").Required(),
		"age":  Int().GT(18).Required(),
	})

	var o User
	errs := extendedSchema.Parse(map[string]any{
		"name": "hello",
		"age":  20,
	}, &o)

	assert.NotEmpty(t, errs)
	assert.NotEmpty(t, tutils.FindByPath(errs, "name"))

	errs = extendedSchema.Parse(map[string]any{
		"name": "world",
		"age":  20,
	}, &o)

	assert.Nil(t, errs)
	assert.Equal(t, o.Name, "world")
	assert.Equal(t, o.Age, 20)
}

func TestStructOmitKeepsStrict(t *testing.T) {
	schema := Struct(Shape{
		"name": String(),
		"age":  Int(),
	}).Strict().Omit("age")
	var dest strictObj

	errs := schema.Parse(map[string]any{"name": "a", "age": 1}, &dest)

	assert.Equal(t, map[string][]string{
		zconst.ISSUE_KEY_ROOT: {"unrecognized keys: [age]"},
	}, Issues.Flatten(errs))
}

func TestStructPickKeepsStrict(t *testing.T) {
	schema := Struct(Shape{
		"name": String(),
		"age":  Int(),
	}).Strict().Pick("name")
	var dest strictObj

	errs := schema.Parse(map[string]any{"name": "a", "age": 1}, &dest)

	assert.Equal(t, map[string][]string{
		zconst.ISSUE_KEY_ROOT: {"unrecognized keys: [age]"},
	}, Issues.Flatten(errs))
}

func TestStructExtendKeepsStrict(t *testing.T) {
	schema := Struct(Shape{
		"name": String(),
	}).Strict().Extend(Shape{
		"age": Int(),
	})
	var dest strictObj

	errs := schema.Parse(map[string]any{"name": "a", "age": 1, "foo": 1}, &dest)

	assert.Equal(t, map[string][]string{
		zconst.ISSUE_KEY_ROOT: {"unrecognized keys: [foo]"},
	}, Issues.Flatten(errs))
}

func TestStructMergeUsesOtherStrict(t *testing.T) {
	nameSchema := Struct(Shape{
		"name": String(),
	})
	ageSchema := Struct(Shape{
		"age": Int(),
	}).Strict()
	var dest strictObj

	errs := nameSchema.Merge(ageSchema).Parse(map[string]any{"name": "a", "age": 1, "foo": 1}, &dest)

	assert.Equal(t, map[string][]string{
		zconst.ISSUE_KEY_ROOT: {"unrecognized keys: [foo]"},
	}, Issues.Flatten(errs))
}

func TestStructMergeIgnoresBaseStrict(t *testing.T) {
	nameSchema := Struct(Shape{
		"name": String(),
	}).Strict()
	ageSchema := Struct(Shape{
		"age": Int(),
	})
	var dest strictObj

	errs := nameSchema.Merge(ageSchema).Parse(map[string]any{"name": "a", "age": 1, "foo": 1}, &dest)

	assert.Empty(t, errs)
	assert.Equal(t, strictObj{Name: "a", Age: 1}, dest)
}

func TestStructMergeUsesLastStrict(t *testing.T) {
	nameSchema := Struct(Shape{
		"name": String(),
	})
	ageSchema := Struct(Shape{
		"age": Int(),
	})
	lastSchema := Struct(Shape{
		"name": String(),
	}).Strict()
	var dest strictObj

	errs := nameSchema.Merge(ageSchema, lastSchema).Parse(map[string]any{"name": "a", "age": 1, "foo": 1}, &dest)

	assert.Equal(t, map[string][]string{
		zconst.ISSUE_KEY_ROOT: {"unrecognized keys: [foo]"},
	}, Issues.Flatten(errs))
}

func TestStructMergeIgnoresMiddleStrict(t *testing.T) {
	nameSchema := Struct(Shape{
		"name": String(),
	})
	ageSchema := Struct(Shape{
		"age": Int(),
	}).Strict()
	lastSchema := Struct(Shape{
		"name": String(),
	})
	var dest strictObj

	errs := nameSchema.Merge(ageSchema, lastSchema).Parse(map[string]any{"name": "a", "age": 1, "foo": 1}, &dest)

	assert.Empty(t, errs)
	assert.Equal(t, strictObj{Name: "a", Age: 1}, dest)
}

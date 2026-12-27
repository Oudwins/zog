package zog

import (
	"testing"
	"time"

	"github.com/Oudwins/zog/i18n/en"
	"github.com/Oudwins/zog/pkgs/internals/tutils"
	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

func TestValidateStructCatchPreservesSiblingIssue(t *testing.T) {
	schema := Struct(Shape{
		"a": String().Min(5).Catch("fixed"),
		"b": Ptr(Int()).NotNil(),
	})
	type record struct {
		A string
		B *int
	}
	for input, want := range map[string]string{"bad": "fixed", "valid": "valid"} {
		t.Run(input, func(t *testing.T) {
			for range 100 {
				out := record{A: input}
				issues := schema.Validate(&out)
				assert.Equal(t, want, out.A)
				if !assert.Len(t, issues, 1) || !assert.Len(t, tutils.FindByPath(issues, "b"), 1) {
					return
				}
				assert.Equal(t, zconst.IssueCodeNotNil, issues[0].Code)
			}
		})
	}
}

type validateObj struct {
	Str string
	In  int
	Fl  float64
	Bol bool
	Tim time.Time
}

var validateObjSchema = Struct(Shape{
	"str": String().Required(),
	"in":  Int().Required(),
	"fl":  Float().Required(),
	"bol": Bool().Required(),
	"tim": Time().Required(),
})

func TestValidateStructExample(t *testing.T) {
	o := validateObj{
		Str: "hello",
		In:  10,
		Fl:  10.5,
		Bol: true,
		Tim: time.Date(2024, 8, 6, 0, 0, 0, 0, time.UTC),
	}

	errs := validateObjSchema.Validate(&o)
	assert.Empty(t, errs)
	assert.Equal(t, "hello", o.Str)
}

var validateNestedSchema = Struct(Shape{
	"str":    String().Required(),
	"schema": Struct(Shape{"str": String().Required()}),
})

func TestValidateStructNestedStructs(t *testing.T) {
	v := struct {
		Str    string
		Schema struct {
			Str string
		}
	}{
		Str: "hello",
		Schema: struct {
			Str string
		}{
			Str: "hello",
		},
	}

	errs := validateNestedSchema.Validate(&v)
	assert.Empty(t, errs)
	assert.Equal(t, "hello", v.Str)
	assert.Equal(t, "hello", v.Schema.Str)

	v2 := struct {
		Str    string
		Schema struct {
			Str string
		}
	}{
		Schema: struct {
			Str string
		}{},
	}

	errs = validateNestedSchema.Validate(&v2)
	assert.NotEmpty(t, errs)
}

func TestValidateStructOptional(t *testing.T) {
	type TestStruct struct {
		Str string `zog:"str"`
		In  int    `zog:"in"`
		Fl  float64
		Bol bool
		Tim time.Time
	}

	var validateOptionalSchema = Ptr(Struct(Shape{
		"str": String().Required(),
		"in":  Int().Required(),
		"fl":  Float().Required(),
		"bol": Bool().Required(),
		"tim": Time().Required(),
	}))

	var o *TestStruct
	errs := validateOptionalSchema.Validate(&o)
	assert.Empty(t, errs)
}

func TestValidateStructCustomTestInSchema(t *testing.T) {
	type CustomStruct struct {
		Str string `zog:"str"`
		Num int    `zog:"num"`
	}

	// Create a custom test function
	customTest := func(val *int, ctx Ctx) bool {
		return *val > 0
	}

	// Create a schema with a custom test
	schema := Struct(Shape{
		"str": String().Required(),
		"num": Int().TestFunc(customTest),
	})

	obj := CustomStruct{
		Str: "hello",
		Num: 10,
	}

	errs := schema.Validate(&obj)
	assert.Empty(t, errs)
	assert.Equal(t, "hello", obj.Str)
	assert.Equal(t, 10, obj.Num)

	obj = CustomStruct{
		Str: "hello",
		Num: -10,
	}

	errs = schema.Validate(&obj)
	assert.NotEmpty(t, errs)
	numErrs := tutils.FindByPath(errs, "num")
	assert.Equal(t, en.Map[zconst.TypeNumber][zconst.IssueCodeFallback], numErrs[0].Message)
}

func TestValidateStructCustomTest(t *testing.T) {
	type CustomStruct struct {
		Str string `zog:"str"`
	}

	schema := Struct(Shape{
		"str": String(),
	}).TestFunc(func(val any, ctx Ctx) bool {
		s := val.(*CustomStruct)
		return s.Str == "valid"
	}, Message("customTest"))

	obj := CustomStruct{
		Str: "invalid",
	}

	errs := schema.Validate(&obj)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "customTest", errs[0].Message)

	obj.Str = "valid"
	errs = schema.Validate(&obj)
	assert.Empty(t, errs)
}

func TestValidateStructPostTransforms(t *testing.T) {
	type TestStruct struct {
		Value string
	}

	postTransform := func(val any, ctx Ctx) error {
		if s, ok := val.(*TestStruct); ok {
			s.Value = "post_" + s.Value
		}
		return nil
	}

	schema := Struct(Shape{
		"value": String().Required(),
	}).Transform(postTransform)

	output := TestStruct{Value: "original"}

	errs := schema.Validate(&output)
	assert.Empty(t, errs)
	assert.Equal(t, "post_original", output.Value)
}

func TestValidateStructPassThroughRequired(t *testing.T) {
	type TestStruct struct {
		Somefield string
	}

	schema := Struct(Shape{
		"somefield": String().Required(),
	})

	output := TestStruct{
		Somefield: "someValue",
	}

	errs := schema.Validate(&output)
	assert.Empty(t, errs)
	assert.Equal(t, "someValue", output.Somefield)

	var output2 TestStruct
	errs = schema.Validate(&output2)
	assert.NotEmpty(t, errs)
	somefieldErrs := tutils.FindByPath(errs, "somefield")
	assert.Equal(t, zconst.IssueCodeRequired, somefieldErrs[0].Code)
}

func TestValidateStructGetType(t *testing.T) {
	s := Struct(Shape{
		"field": String(),
	})
	assert.Equal(t, zconst.TypeStruct, s.getType())
}

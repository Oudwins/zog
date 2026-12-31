package zog

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Oudwins/zog/pkgs/internals/tutils"
	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

// !STRUCTS

type User struct {
	Name string
}

type Team struct {
	Users []User
}

func TestSliceOfStructs(t *testing.T) {

	var userSchema = Struct(Shape{
		"name": String().Required(),
	})

	var teamSchema = Struct(Shape{
		"users": Slice(userSchema),
	})

	var data = map[string]interface{}{
		"users": []interface{}{
			map[string]interface{}{
				"name": "Jane",
			},
			map[string]interface{}{
				"name": "John",
			},
		},
	}
	var team Team

	errs := teamSchema.Parse(data, &team)
	assert.Empty(t, errs)
	assert.Len(t, team.Users, 2)
	assert.Equal(t, team.Users[0].Name, "Jane")
	assert.Equal(t, team.Users[1].Name, "John")

	data = map[string]interface{}{
		"users": []interface{}{
			map[string]interface{}{},
			map[string]interface{}{},
		},
	}
	errs = teamSchema.Parse(data, &team)
	errsM := Issues.Flatten(errs)

	assert.Len(t, errsM["users[0].name"], 1)
	assert.Len(t, errsM["users[1].name"], 1)
	tutils.VerifyDefaultIssueMessages(t, errs)
}

func TestSliceOptionalSlice(t *testing.T) {
	s := []string{}
	schema := Slice(String()) // should be optional by default

	errs := schema.Parse(nil, &s)
	assert.Nil(t, errs)
	assert.Len(t, s, 0)

	schema.Required().Optional() // should override required
	errs = schema.Parse(nil, &s)
	assert.Nil(t, errs)
	assert.Len(t, s, 0)
}

func TestSliceRequired(t *testing.T) {
	s := []string{}
	customMsg := "This slice is required and cannot be empty"
	schema := Slice(String()).Required(Message(customMsg))

	// Test with nil value
	errs := schema.Parse(nil, &s)
	assert.NotNil(t, errs)
	assert.Equal(t, customMsg, errs[0].Message)

	// Test with empty slice
	errs = schema.Parse([]string{}, &s)
	assert.Nil(t, errs)
	assert.Len(t, s, 0)

}
func TestSliceDefaultCoercing(t *testing.T) {
	s := []string{}
	schema := Slice(String())
	errs := schema.Parse("a", &s)
	assert.Nil(t, errs)
	assert.Len(t, s, 1)
	assert.Equal(t, s[0], "a")
}

func TestSliceDefault(t *testing.T) {
	schema := Slice(String()).Default([]string{"a", "b", "c"})
	s := []string{}
	err := schema.Parse(nil, &s)
	assert.Nil(t, err)
	assert.Len(t, s, 3)
	assert.Equal(t, s[0], "a")
	assert.Equal(t, s[1], "b")
	assert.Equal(t, s[2], "c")
}

func TestSliceDefaultFuncParse(t *testing.T) {
	defaultCalls := 0
	schema := Slice(String()).DefaultFunc(func() []string {
		defaultCalls++
		return []string{"x", "y"}
	})
	s := []string{}
	err := schema.Parse(nil, &s)
	assert.Nil(t, err)
	assert.Equal(t, []string{"x", "y"}, s)
	assert.Equal(t, 1, defaultCalls)
}

func TestSlicePassSchema(t *testing.T) {

	s := []string{}
	schema := Slice(String().Required())

	errs := schema.Parse([]any{"a", "b", "c"}, &s)
	assert.Nil(t, errs)
	assert.Len(t, s, 3)
	assert.Equal(t, s[0], "a")
	assert.Equal(t, s[1], "b")
	assert.Equal(t, s[2], "c")
}

func TestSliceErrors(t *testing.T) {
	s := []string{}
	schema := Slice(String().Required().Min(2))

	errs := schema.Parse([]any{"a", "b"}, &s)
	assert.Len(t, tutils.FindByPath(errs, "[0]"), 1)
	assert.Len(t, tutils.FindByPath(errs, "[1]"), 1)
	assert.Empty(t, tutils.FindByPath(errs, "[2]"))
	tutils.VerifyDefaultIssueMessages(t, errs)
}

func TestSliceTransform(t *testing.T) {
	s := []string{}
	schema := Slice(String()).Transform(func(s *[]string, ctx Ctx) error {
		for i := 0; i < len(*s); i++ {
			(*s)[i] = strings.ToUpper((*s)[i])
		}
		return nil
	})

	errs := schema.Parse([]string{"a", "b", "c"}, &s)

	assert.Nil(t, errs)
	assert.Len(t, s, 3)
	assert.Equal(t, []string{"A", "B", "C"}, s)
}

// VALIDATORS

func TestSliceLen(t *testing.T) {
	s := []string{}

	els := []string{"a", "b", "c", "d", "e"}
	schema := Slice(String().Required()).Len(2)
	errs := schema.Parse(els[:2], &s)
	assert.Len(t, s, 2)
	assert.Nil(t, errs)
	errs = schema.Parse(els[:1], &s)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)
	// min
	schema = Slice(String().Required()).Min(2)
	errs = schema.Parse(els[:4], &s)
	assert.Nil(t, errs)
	errs = schema.Parse(els[:1], &s)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)
	// max
	schema = Slice(String().Required()).Max(3)
	errs = schema.Parse(els[:1], &s)
	assert.Nil(t, errs)
	errs = schema.Parse(els[:4], &s)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)
}

func TestSliceContains(t *testing.T) {

	s := []string{}
	items := []string{"a", "b", "c"}

	schema := Slice(String()).Contains("a")
	errs := schema.Parse(items, &s)
	assert.Nil(t, errs)
	assert.Len(t, s, 3)

	schema = Slice(String()).Contains("d")
	errs = schema.Parse(items, &s)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)
}

func TestSliceCustomTest(t *testing.T) {
	input := []string{"abc", "defg", "hijkl"}
	s := []string{}
	schema := Slice(String()).TestFunc(func(x *[]string, ctx Ctx) bool {
		return reflect.DeepEqual(input, *x)
	}, Message("custom"))
	errs := schema.Parse(input, &s)
	assert.Nil(t, errs)
	assert.Equal(t, input, s)
	errs = schema.Parse(input[1:], &s)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "custom", errs[0].Message)
	// assert.Equal(t, "custom_test", rootErrs[0].Code())
}

func TestSliceSchemaOption(t *testing.T) {
	s := Slice(String(), WithCoercer(func(original any) (value any, err error) {
		return []string{"coerced"}, nil
	}))

	var result []string
	err := s.Parse(123, &result)
	assert.Nil(t, err)
	assert.Equal(t, []string{"coerced"}, result)
}

func TestSliceGetType(t *testing.T) {
	s := Slice(String())
	assert.Equal(t, zconst.TypeSlice, s.getType())
}

func TestSliceTest(t *testing.T) {
	test := TestFunc("first", func(v *[]string, _ Ctx) bool { return (*v)[0] == "a" }, Message("expected a"))
	s := Slice(String()).Test(test)
	var out []string
	issues := s.Parse([]string{"b"}, &out)
	if assert.Len(t, issues, 1) {
		assert.Equal(t, "expected a", issues[0].Message)
	}
}

func TestSliceCatchOnlyReplacesFailingItems(t *testing.T) {
	s := Slice(String().Min(3).Catch("x"))
	var out []string
	errs := s.Parse([]string{"a", "hello", "world"}, &out)
	assert.Empty(t, errs)
	assert.Equal(t, []string{"x", "hello", "world"}, out)
}

func TestSliceCatchDoesNotHideSiblingIssue(t *testing.T) {
	s := Slice(Preprocess(func(v string, _ Ctx) (string, error) {
		if v == "bad" {
			return "", errors.New("bad item")
		}
		return v, nil
	}, String().Min(5).Catch("fixed")))

	for value, expected := range map[string]string{"hi": "fixed", "hello": "hello"} {
		var out []string
		errs := s.Parse([]string{value, "bad"}, &out)
		assert.Equal(t, expected, out[0])
		if assert.Len(t, errs, 1) {
			assert.Equal(t, []string{"[1]"}, errs[0].Path)
		}
	}
}

func TestSliceTransformErrorDoesNotSkipSiblingTests(t *testing.T) {
	s := Slice(String().Transform(func(v *string, _ Ctx) error {
		if *v == "bad" {
			return errors.New("bad item")
		}
		return nil
	}).Min(3).Max(4))

	var out []string
	errs := s.Parse([]string{"bad", "a", "hello"}, &out)
	assert.Len(t, errs, 3)
	assert.True(t, tutils.HasPath(errs, "[0]"))
	assert.True(t, tutils.HasPath(errs, "[1]"))
	assert.True(t, tutils.HasPath(errs, "[2]"))
}

type slicePathRow struct {
	Cells [][]string
}

type slicePathTable struct {
	Rows []slicePathRow
}

var slicePathSchema = Struct(Shape{"rows": Slice(Struct(Shape{"cells": Slice(Slice(String().Min(2, Message("too short"))))}))})

// Every way of reading the path of the only invalid cell, rows[1].cells[0][11]
func assertSlicePathOutput(t *testing.T, errs ZogIssueList) {
	t.Helper()
	if !assert.Len(t, errs, 1) {
		return
	}
	assert.Equal(t, []string{"rows", "[1]", "cells", "[0]", "[11]"}, errs[0].Path)
	assert.Equal(t, "rows[1].cells[0][11]", errs[0].PathString())
	assert.Equal(t, map[string][]string{"rows[1].cells[0][11]": {"too short"}}, Issues.Flatten(errs))

	want := ZogIssueList{{Path: []string{"rows", "[1]", "cells", "[0]", "[11]"}, Message: "too short"}}
	assert.Equal(t, Issues.Treeify(want), Issues.Treeify(errs))
	assert.Equal(t, Issues.Prettify(want), Issues.Prettify(errs))
}

func TestSliceNestedIssuePath(t *testing.T) {
	cells := strings.Split(strings.Repeat("ok,", 11)+"x", ",")
	var dest slicePathTable
	errs := slicePathSchema.Parse(map[string]any{"rows": []any{
		map[string]any{"cells": [][]string{{"ok"}}},
		map[string]any{"cells": [][]string{cells, {"ok"}}},
	}}, &dest)
	assertSlicePathOutput(t, errs)
}

func TestSliceLargeIndexIssuePath(t *testing.T) {
	data := make([]int, 12346)
	for i := range data {
		data[i] = 1
	}
	data[12345] = 5
	var dest []int
	errs := Slice(Int().LT(5)).Parse(data, &dest)
	assert.Len(t, errs, 1)
	assert.Equal(t, []string{"[12345]"}, errs[0].Path)
	assert.Equal(t, "[12345]", errs[0].PathString())
}

func TestSliceIssuePathKeptAfterParse(t *testing.T) {
	schema := Slice(Slice(String().Min(2)))
	var dest [][]string
	kept := schema.Parse([][]string{{"ok"}, {"ok", "ok", "x"}}, &dest)[0].Path
	for range 10 {
		assert.Len(t, schema.Parse([][]string{{"x", "x"}, {"x"}}, &dest), 3)
	}
	assert.Equal(t, []string{"[1]", "[2]"}, kept)
}

func TestSliceIssuePathCanBeModifiedAfterParse(t *testing.T) {
	schema := Slice(Slice(String().Min(2).Contains("y")))
	data := [][]string{{"x", "x"}}
	var dest [][]string
	errs := schema.Parse(data, &dest)
	assert.Len(t, errs, 4)
	errs[0].Path[0] = "changed"
	errs[0].Path = append(errs[0].Path, "more")

	assert.Equal(t, []string{"changed", "[0]", "more"}, errs[0].Path)
	assert.Equal(t, []string{"[0]", "[0]"}, errs[1].Path)
	assert.Equal(t, []string{"[0]", "[1]"}, errs[2].Path)
	assert.Equal(t, []string{"[0]", "[0]"}, schema.Parse(data, &dest)[0].Path)
}

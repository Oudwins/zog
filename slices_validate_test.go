package zog

import (
	"errors"
	"strings"
	"testing"

	"github.com/Oudwins/zog/pkgs/internals/tutils"
	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

func TestValidateSliceRequired(t *testing.T) {
	validator := Slice(String())
	dest := []string{"test"}
	errs := validator.Validate(&dest)
	if len(errs) > 0 {
		t.Errorf("Expected no errors, got %v", errs)
	}
	assert.Equal(t, []string{"test"}, dest)

	validator = validator.Required()
	dest = []string{}
	errs = validator.Validate(&dest)
	if len(errs) == 0 {
		t.Errorf("Expected errors, got none")
	}
	tutils.VerifyDefaultIssueMessages(t, errs)
}

func TestValidateSliceOptional(t *testing.T) {
	validator := Slice(String()).Optional()
	dest := []string{"test"}
	errs := validator.Validate(&dest)
	if len(errs) > 0 {
		t.Errorf("Expected no errors, got %v", errs)
	}
	dest = []string{}
	errs = validator.Validate(&dest)
	if len(errs) > 0 {
		t.Errorf("Expected no errors, got %v", errs)
	}
}

func TestValidateSliceDefault(t *testing.T) {
	validator := Slice(String()).Default([]string{"default"})
	dest := []string{}
	errs := validator.Validate(&dest)
	if len(errs) > 0 {
		t.Errorf("Expected no errors, got %v", errs)
	}
	assert.Equal(t, []string{"default"}, dest)
}

func TestValidateSliceDefaultFunc(t *testing.T) {
	defaultCalls := 0
	validator := Slice(String()).DefaultFunc(func() []string {
		defaultCalls++
		return []string{"default"}
	})
	dest := []string{}
	errs := validator.Validate(&dest)
	if len(errs) > 0 {
		t.Errorf("Expected no errors, got %v", errs)
	}
	assert.Equal(t, []string{"default"}, dest)
	assert.Equal(t, 1, defaultCalls)
}

func TestValidateSliceTransform(t *testing.T) {
	transform := func(v *[]string, ctx Ctx) error {
		for i := range *v {
			(*v)[i] = strings.ToUpper((*v)[i])
		}
		return nil
	}

	validator := Slice(String()).Transform(transform)
	dest := []string{"test", "example"}
	errs := validator.Validate(&dest)
	if len(errs) > 0 {
		t.Errorf("Expected no errors, got %v", errs)
	}
	assert.Equal(t, []string{"TEST", "EXAMPLE"}, dest)
}

func TestValidateSliceLen(t *testing.T) {
	validator := Slice(String()).Len(2)
	dest := []string{"test", "example"}
	errs := validator.Validate(&dest)
	if len(errs) > 0 {
		t.Errorf("Expected no errors, got %v", errs)
	}

	dest = []string{"test"}
	errs = validator.Validate(&dest)
	if len(errs) == 0 {
		t.Errorf("Expected errors, got none")
	}
	tutils.VerifyDefaultIssueMessages(t, errs)
}

func TestValidateSliceMin(t *testing.T) {
	validator := Slice(String()).Min(2)
	dest := []string{"test", "example", "extra"}
	errs := validator.Validate(&dest)
	if len(errs) > 0 {
		t.Errorf("Expected no errors, got %v", errs)
	}

	dest = []string{"test"}
	errs = validator.Validate(&dest)
	if len(errs) == 0 {
		t.Errorf("Expected errors, got none")
	}
	tutils.VerifyDefaultIssueMessages(t, errs)
}

func TestValidateSliceMax(t *testing.T) {
	validator := Slice(String()).Max(2)
	dest := []string{"test", "example"}
	errs := validator.Validate(&dest)
	if len(errs) > 0 {
		t.Errorf("Expected no errors, got %v", errs)
	}

	dest = []string{"test", "example", "extra"}
	errs = validator.Validate(&dest)
	if len(errs) == 0 {
		t.Errorf("Expected errors, got none")
	}
	tutils.VerifyDefaultIssueMessages(t, errs)
}

func TestValidateSliceContains(t *testing.T) {
	validator := Slice(String()).Contains("test")
	dest := []string{"test", "example"}
	errs := validator.Validate(&dest)
	if len(errs) > 0 {
		t.Errorf("Expected no errors, got %v", errs)
	}

	dest = []string{"example", "sample"}
	errs = validator.Validate(&dest)
	if len(errs) == 0 {
		t.Errorf("Expected errors, got none")
	}
	tutils.VerifyDefaultIssueMessages(t, errs)
}

func TestValidateSliceCustomTest(t *testing.T) {
	validator := Slice(String()).TestFunc(func(v *[]string, ctx Ctx) bool {
		return len(*v) > 0 && (*v)[0] == "test"
	}, Message("custom"))

	dest := []string{"test", "example"}
	errs := validator.Validate(&dest)
	if len(errs) > 0 {
		t.Errorf("Expected no errors, got %v", errs)
	}

	dest = []string{"wrong", "example"}
	errs = validator.Validate(&dest)
	if len(errs) == 0 {
		t.Errorf("Expected errors, got none")
	}
	assert.Equal(t, "custom", errs[0].Message)
	// assert.Equal(t, "custom_test", rootErrs[0].Code())
}

// TODO not yet supported
// func TestValidateSliceNestedValidation(t *testing.T) {
// 	type User struct {
// 		Name string
// 	}

// 	userSchema := Struct(Shape{
// 		"name": String().Required(),
// 	})

// 	validator := Slice(userSchema)
// 	dest := []User{
// 		{Name: "John"},
// 		{Name: "Jane"},
// 	}

// 	errs := validator.Validate(&dest)
// 	if len(errs) > 0 {
// 		t.Errorf("Expected no errors, got %v", errs)
// 	}

// 	dest = []User{
// 		{Name: ""},
// 		{Name: ""},
// 	}

// 	errs = validator.Validate(&dest)
// 	assert.NotEmpty(t, errs)
// 	assert.NotEmpty(t, errs["[0].name"])
// 	assert.NotEmpty(t, errs["[1].name"])
// }

func TestValidateSliceMultipleValidators(t *testing.T) {
	validator := Slice(String()).
		Min(2, Message("too short")).
		Max(4, Message("too long")).
		Contains("test", Message("must contain test"))

	dest := []string{"test", "example"}
	errs := validator.Validate(&dest)
	if len(errs) > 0 {
		t.Errorf("Expected no errors, got %v", errs)
	}

	dest = []string{"wrong"}
	errs = validator.Validate(&dest)
	assert.NotEmpty(t, errs)
	m := Issues.Flatten(errs)
	rootErrs := m[zconst.ISSUE_KEY_ROOT]
	assert.Contains(t, rootErrs, "too short")
	assert.Contains(t, rootErrs, "must contain test")
	assert.Len(t, rootErrs, 2)

	dest = []string{"a", "b", "c", "d", "e"}
	errs = validator.Validate(&dest)
	assert.NotEmpty(t, errs)
	rootErrs = Issues.Flatten(errs)[zconst.ISSUE_KEY_ROOT]
	assert.Contains(t, rootErrs, "too long")
	assert.Contains(t, rootErrs, "must contain test")
	assert.Len(t, rootErrs, 2)
}

func TestValidateSliceNot(t *testing.T) {
	tests := map[string]struct {
		schema    *SliceSchema[int]
		value     []int
		expectErr bool
	}{
		"not len true": {
			schema:    Slice(Int()).Not().Len(2),
			value:     []int{1},
			expectErr: false,
		},
		"not len false": {
			schema:    Slice(Int()).Not().Len(2),
			value:     []int{1, 2},
			expectErr: true,
		},
		"not contains true": {
			schema:    Slice(Int()).Not().Contains(3),
			value:     []int{1, 2},
			expectErr: false,
		},
		"not contains false": {
			schema:    Slice(Int()).Not().Contains(1),
			value:     []int{1, 2},
			expectErr: true,
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			errs := tc.schema.Validate(&tc.value)
			if tc.expectErr {
				assert.NotEmpty(t, errs)
				tutils.VerifyDefaultIssueMessages(t, errs)
			} else {
				assert.Empty(t, errs)
			}
		})
	}
}

func TestValidateSliceTest(t *testing.T) {
	s := Slice(Int()).Test(TestFunc("positive", func(v *[]int, _ Ctx) bool { return (*v)[0] > 0 }))
	assert.Empty(t, s.Validate(&[]int{1}))
	assert.Len(t, s.Validate(&[]int{-1}), 1)
}

func TestValidateSliceCatchDoesNotHideSiblingIssue(t *testing.T) {
	s := Slice(Preprocess(func(v *string, _ Ctx) (string, error) {
		if *v == "bad" {
			return "", errors.New("bad item")
		}
		return *v, nil
	}, String().Min(5).Catch("fixed")))

	for value, expected := range map[string]string{"hi": "fixed", "hello": "hello"} {
		data := []string{value, "world", "bad"}
		errs := s.Validate(&data)
		assert.Equal(t, expected, data[0])
		assert.Equal(t, "world", data[1])
		if assert.Len(t, errs, 1) {
			assert.Equal(t, []string{"[2]"}, errs[0].Path)
		}
	}
}

func TestValidateSliceNestedIssuePath(t *testing.T) {
	cells := strings.Split(strings.Repeat("ok,", 11)+"x", ",")
	errs := slicePathSchema.Validate(&slicePathTable{Rows: []slicePathRow{
		{Cells: [][]string{{"ok"}}},
		{Cells: [][]string{cells, {"ok"}}},
	}})
	assertSlicePathOutput(t, errs)
}

func TestValidateSliceLargeIndexIssuePath(t *testing.T) {
	data := make([]int, 12346)
	for i := range data {
		data[i] = 1
	}
	data[12345] = 5
	errs := Slice(Int().LT(5)).Validate(&data)
	assert.Len(t, errs, 1)
	assert.Equal(t, []string{"[12345]"}, errs[0].Path)
	assert.Equal(t, "[12345]", errs[0].PathString())
}

func TestValidateSliceIssuePathKeptAfterValidate(t *testing.T) {
	schema := Slice(Slice(String().Min(2)))
	kept := schema.Validate(&[][]string{{"ok"}, {"ok", "ok", "x"}})[0].Path
	for range 10 {
		assert.Len(t, schema.Validate(&[][]string{{"x", "x"}, {"x"}}), 3)
	}
	assert.Equal(t, []string{"[1]", "[2]"}, kept)
}

func TestValidateSliceIssuePathCanBeModifiedAfterValidate(t *testing.T) {
	schema := Slice(Slice(String().Min(2).Contains("y")))
	data := [][]string{{"x", "x"}}
	errs := schema.Validate(&data)
	assert.Len(t, errs, 4)
	errs[0].Path[0] = "changed"
	errs[0].Path = append(errs[0].Path, "more")

	assert.Equal(t, []string{"changed", "[0]", "more"}, errs[0].Path)
	assert.Equal(t, []string{"[0]", "[0]"}, errs[1].Path)
	assert.Equal(t, []string{"[0]", "[1]"}, errs[2].Path)
	assert.Equal(t, []string{"[0]", "[0]"}, schema.Validate(&data)[0].Path)
}

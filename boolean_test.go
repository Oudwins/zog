package zog

import (
	"fmt"
	"testing"
	"time"

	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/pkgs/internals/tutils"
	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

func TestBoolParse(t *testing.T) {
	tests := []struct {
		name      string
		data      any
		expectErr bool
		expected  bool
	}{
		{
			name:     "Valid true value",
			data:     true,
			expected: true,
		},
		{
			name:     "Valid false value",
			data:     false,
			expected: false,
		},
		{
			name:     "Signed integer zero",
			data:     int64(0),
			expected: false,
		},
		{
			name:     "Signed integer one",
			data:     int64(1),
			expected: true,
		},
		{
			name:     "Unsigned integer zero",
			data:     uint64(0),
			expected: false,
		},
		{
			name:     "Unsigned integer one",
			data:     uint64(1),
			expected: true,
		},
		{
			name:      "Invalid value",
			data:      "invalid",
			expectErr: true,
			expected:  false, // Since it's an invalid value, it should default to false
		},
	}

	boolProc := Bool()

	for i, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var result bool
			errs := boolProc.Parse(test.data, &result)

			if len(errs) > 0 && !test.expectErr {
				t.Errorf("Unexpected errors i = %d: %v", i, errs)
			}
			if len(errs) > 0 {
				tutils.VerifyDefaultIssueMessages(t, errs)
			}

			if result != test.expected {
				t.Errorf("Expected %v, but got %v", test.expected, result)
			}
		})
	}
}

func TestBoolSchemaOption(t *testing.T) {
	s := Bool(WithCoercer(func(original any) (value any, err error) {
		return true, nil
	}))

	var result bool
	err := s.Parse("asdasdas", &result)
	assert.Nil(t, err)
	assert.Equal(t, true, result)
}

func TestExecOption(t *testing.T) {
	t.Run("Parse context is passed to parsing option", func(t *testing.T) {
		boolProc := Bool()
		var result bool
		var contextPassed bool

		// Create a fake parsing option that checks if it receives a Ctx
		fakeOption := func(p *p.ExecCtx) {
			if p != nil {
				contextPassed = true
			}
		}

		errs := boolProc.Parse(true, &result, fakeOption)

		if len(errs) > 0 {
			t.Errorf("Unexpected errors: %v", errs)
		}

		if !contextPassed {
			t.Error("Parse context was not passed to the parsing option")
		}
	})
}

func TestBoolRequired(t *testing.T) {
	tests := []struct {
		name      string
		data      interface{}
		expectErr bool
		expected  bool
	}{
		{
			name:     "Valid true value",
			data:     true,
			expected: true,
		},
		{
			name:     "Valid false value",
			data:     false,
			expected: false,
		},
		{
			name:      "Nil value",
			data:      nil,
			expectErr: true,
		},
	}

	boolProc := Bool().Required(Message("test"))

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var result bool
			errs := boolProc.Parse(test.data, &result)

			if (len(errs) > 0) != test.expectErr {
				t.Errorf("On Run %s -> Expected error: %v, got: %v", test.name, test.expectErr, errs)
			}

			if test.expectErr && errs[0].Message != "test" {
				t.Errorf("On Run %s -> Expected error: %v, got: %v", test.name, "test", errs[0].Message)
			}

			if !test.expectErr && result != test.expected {
				t.Errorf("On Run %s -> Expected %v, but got %v", test.name, test.expected, result)
			}
		})
	}
}

func TestBoolOptional(t *testing.T) {
	tests := []struct {
		name      string
		data      interface{}
		expectErr bool
		expected  bool
	}{
		{
			name:     "Valid true value",
			data:     true,
			expected: true,
		},
		{
			name:     "Valid false value",
			data:     false,
			expected: false,
		},
		{
			name:     "Nil value",
			data:     nil,
			expected: false, // Default value for bool
		},
	}

	boolProc := Bool().Optional()

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var result bool
			errs := boolProc.Parse(test.data, &result)

			if (len(errs) > 0) != test.expectErr {
				t.Errorf("Expected error: %v, got: %v", test.expectErr, errs)
			}

			if len(errs) > 0 {
				tutils.VerifyDefaultIssueMessages(t, errs)
			}

			if result != test.expected {
				t.Errorf("Expected %v, but got %v", test.expected, result)
			}
		})
	}
}

func TestBoolDefault(t *testing.T) {
	tests := []struct {
		name      string
		data      interface{}
		default_  bool
		expectErr bool
		expected  bool
	}{
		{
			name:     "Valid true value",
			data:     true,
			default_: false,
			expected: true,
		},
		{
			name:     "Valid false value",
			data:     false,
			default_: true,
			expected: false,
		},
		{
			name:     "Nil value with true default",
			data:     nil,
			default_: true,
			expected: true,
		},
		{
			name:     "Nil value with false default",
			data:     nil,
			default_: false,
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			boolProc := Bool().Default(test.default_)
			var result bool
			errs := boolProc.Parse(test.data, &result)

			if (len(errs) > 0) != test.expectErr {
				t.Errorf("%s -> Expected error: %v, got: %v", test.name, test.expectErr, errs)
			}

			if len(errs) > 0 {
				tutils.VerifyDefaultIssueMessages(t, errs)
			}

			if result != test.expected {
				t.Errorf("%s -> Expected %v, but got %v", test.name, test.expected, result)
			}
		})
	}
}

func TestBoolCatch(t *testing.T) {
	tests := []struct {
		name      string
		data      interface{}
		catch     bool
		expectErr bool
		expected  bool
	}{
		{
			name:     "Valid true value",
			data:     true,
			catch:    false,
			expected: true,
		},
		{
			name:     "Valid false value",
			data:     false,
			catch:    true,
			expected: false,
		},
		{
			name:      "Invalid value with true catch",
			data:      "invalid",
			catch:     true,
			expectErr: false,
			expected:  true,
		},
		{
			name:      "Invalid value with false catch",
			data:      "invalid",
			catch:     false,
			expectErr: false,
			expected:  false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			boolProc := Bool().Catch(test.catch)
			var result bool
			errs := boolProc.Parse(test.data, &result)

			if (len(errs) > 0) != test.expectErr {
				t.Errorf("%s -> Expected error: %v, got: %v", test.name, test.expectErr, errs)
			}

			if len(errs) > 0 {
				tutils.VerifyDefaultIssueMessages(t, errs)
			}

			if result != test.expected {
				t.Errorf("%s -> Expected %v, but got %v", test.name, test.expected, result)
			}
		})
	}
}

func TestBoolDefaultFuncAndCatchFuncParse(t *testing.T) {
	defaultCalls := 0
	catchCalls := 0
	boolProc := Bool().Required().True().
		DefaultFunc(func() bool {
			defaultCalls++
			return true
		}).
		CatchFunc(func() bool {
			catchCalls++
			return false
		})
	var result bool

	errs := boolProc.Parse(nil, &result)
	assert.Empty(t, errs)
	assert.True(t, result)
	assert.Equal(t, 1, defaultCalls)
	assert.Equal(t, 0, catchCalls)

	errs = boolProc.Parse(false, &result)
	assert.Empty(t, errs)
	assert.False(t, result)
	assert.Equal(t, 1, defaultCalls)
	assert.Equal(t, 1, catchCalls)
}

func TestBoolTrue(t *testing.T) {
	tests := []struct {
		name      string
		data      interface{}
		expectErr bool
		expected  bool
	}{
		{
			name:     "Valid true value",
			data:     true,
			expected: true,
		},
		{
			name:      "Invalid false value",
			data:      false,
			expectErr: true,
			expected:  false,
		},
	}

	boolProc := Bool().True()

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var result bool
			errs := boolProc.Parse(test.data, &result)

			if (len(errs) > 0) != test.expectErr {
				t.Errorf("Expected error: %v, got: %v", test.expectErr, errs)
			}

			if len(errs) > 0 {
				tutils.VerifyDefaultIssueMessages(t, errs)
			}

			if result != test.expected {
				t.Errorf("Expected %v, but got %v", test.expected, result)
			}
		})
	}
}

func TestBoolFalse(t *testing.T) {
	tests := []struct {
		name      string
		data      interface{}
		expectErr bool
		expected  bool
	}{
		{
			name:     "Valid false value",
			data:     false,
			expected: false,
		},
		{
			name:      "Invalid true value",
			data:      true,
			expectErr: true,
			expected:  true,
		},
	}

	boolProc := Bool().False()

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var result bool
			errs := boolProc.Parse(test.data, &result)

			if (len(errs) > 0) != test.expectErr {
				t.Errorf("Expected error: %v, got: %v", test.expectErr, errs)
			}

			if len(errs) > 0 {
				tutils.VerifyDefaultIssueMessages(t, errs)
			}

			if result != test.expected {
				t.Errorf("Expected %v, but got %v", test.expected, result)
			}
		})
	}
}

func TestBoolTransform(t *testing.T) {
	tests := []struct {
		name      string
		data      interface{}
		transform Transform[*bool]
		expectErr bool
		expected  bool
	}{
		{
			name: "Invert boolean",
			data: true,
			transform: func(val *bool, ctx Ctx) error {
				*val = !*val
				return nil
			},
			expected: false,
		},
		{
			name: "No change",
			data: false,
			transform: func(val *bool, ctx Ctx) error {
				return nil
			},
			expected: false,
		},
		{
			name: "Invalid transform",
			data: true,
			transform: func(val *bool, ctx Ctx) error {
				return fmt.Errorf("invalid operation")
			},
			expectErr: true,
			expected:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			boolProc := Bool().Transform(test.transform)
			var result bool
			errs := boolProc.Parse(test.data, &result)

			if (len(errs) > 0) != test.expectErr {
				t.Errorf("Expected error: %v, got: %v", test.expectErr, errs)
			}

			if len(errs) > 0 {
				tutils.VerifyDefaultIssueMessages(t, errs)
			}

			if result != test.expected {
				t.Errorf("Expected %v, but got %v", test.expected, result)
			}
		})
	}
}

func TestBoolCustomTest(t *testing.T) {
	validator := Bool().TestFunc(func(val *bool, ctx Ctx) bool {
		// Custom test logic here
		return *val == true
	}, Message("custom"))

	tests := []struct {
		name      string
		input     bool
		expectErr bool
	}{
		{
			name:      "valid true value",
			input:     true,
			expectErr: false,
		},
		{
			name:      "invalid false value",
			input:     false,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var dest bool
			errs := validator.Parse(tt.input, &dest)
			if (len(errs) > 0) != tt.expectErr {
				t.Errorf("got errors %v, expectErr %v", errs, tt.expectErr)
			}
			if !tt.expectErr {
				assert.Equal(t, tt.input, dest)
			}
		})
	}
}

func TestBoolGetType(t *testing.T) {
	s := Bool()
	assert.Equal(t, zconst.TypeBool, s.getType())
}

func TestBoolInvalidType(t *testing.T) {
	var nilString *string
	cases := []struct {
		Value any
	}{
		{Value: "string"},
		{Value: 12},
		{Value: time.Now()},
		{Value: 12.5},
		{Value: true},
		{Value: []string{"hello"}},
		{Value: nil},
		{Value: nilString},
	}

	schema := Bool().Required()

	for _, c := range cases {
		ctx, errs := tutils.FakeContextFromValue(c.Value, "boolean")
		schema.process(ctx)
		assert.NotNil(t, errs.List)
		assert.Equal(t, errs.List[0].Code, zconst.IssueCodeInvalidType)

	}
}

func TestBoolReusableTest(t *testing.T) {
	var reject BoolTFunc[*bool] = func(*bool, Ctx) bool { return false }
	s := Bool().Test(TestFunc("reject", reject))
	value := true
	issues := s.Parse(value, &value)
	if assert.Len(t, issues, 1) {
		assert.Equal(t, "reject", issues[0].Code)
	}
}

package zog

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

// Struct box types for testing
type StringBox struct {
	V string
}

func (b *StringBox) Value() string {
	return b.V
}

type StringValuerBox interface {
	Value() string
}

type BoolBox struct {
	Value bool
}

type IntBox struct {
	Value int
}

type Float64Box struct {
	Value float64
}

type TimeBox struct {
	Value time.Time
}

type SliceBox struct {
	Value []string
}

type BoxedUser struct {
	Id   string
	Name string
}

type UserBox struct {
	Value BoxedUser
}

// Interface box types (Valuer pattern)
type StringValuer interface {
	Value() (string, error)
}

type IntValuer interface {
	Value() (int, error)
}

type SliceValuer interface {
	Value() ([]string, error)
}

// Implementations of Valuer interfaces
type myStringValuer struct {
	v string
}

func (m myStringValuer) Value() (string, error) {
	return m.v, nil
}

type myIntValuer struct {
	v int
}

func (m myIntValuer) Value() (int, error) {
	return m.v, nil
}

type mySliceValuer struct {
	v []string
}

func (m mySliceValuer) Value() ([]string, error) {
	return m.v, nil
}

// Error implementations for testing
type errorStringValuer struct {
	v string
}

func (e errorStringValuer) Value() (string, error) {
	return "", errors.New("unbox error")
}

// Nullable type pattern (like sql.NullString)
type NullString struct {
	String string
	Valid  bool
}

// ============================================================================
// 1. Primitive Type Boxing (struct box)
// ============================================================================

func TestBoxedValidateNilPointer(t *testing.T) {
	unboxed, boxed := 0, 0
	s := Boxed(
		String().Min(3),
		func(b *StringBox, _ Ctx) (string, error) {
			unboxed++
			return b.V, nil
		},
		func(v string, _ Ctx) (*StringBox, error) {
			boxed++
			return &StringBox{V: v}, nil
		},
	)

	var box *StringBox
	for name, dest := range map[string]**StringBox{"nil destination": nil, "nil box": &box} {
		t.Run(name, func(t *testing.T) {
			errs := s.Validate(dest)
			if assert.Len(t, errs, 1) {
				assert.Equal(t, zconst.IssueCodeInvalidType, errs[0].Code)
			}
			assert.Zero(t, unboxed)
			assert.Zero(t, boxed)
			assert.Nil(t, box)
		})
	}
	box = &StringBox{V: "hello"}
	assert.Empty(t, s.Validate(&box))
	assert.Equal(t, 1, unboxed)
	assert.Equal(t, 1, boxed)
	assert.Equal(t, "hello", box.V)
}

func TestBoxedValidateNilAfterCatch(t *testing.T) {
	s := Slice(Boxed(
		String().Catch("fallback"),
		func(b *StringBox, _ Ctx) (string, error) { return b.V, nil },
		nil,
	))
	boxes := []*StringBox{{V: "hello"}, nil}
	errs := s.Validate(&boxes)
	if assert.Len(t, errs, 1) {
		assert.Equal(t, zconst.IssueCodeInvalidType, errs[0].Code)
		assert.Equal(t, boxes[1], errs[0].Value)
	}
	assert.Nil(t, boxes[1])
}

func TestBoxedValidateNilInterface(t *testing.T) {
	s := Boxed(
		String(),
		func(b StringValuer, _ Ctx) (string, error) { return b.Value() },
		nil,
	)
	for _, box := range []StringValuer{nil, (*myStringValuer)(nil)} {
		errs := s.Validate(&box)
		if assert.Len(t, errs, 1) {
			assert.Equal(t, zconst.IssueCodeInvalidType, errs[0].Code)
		}
	}
}

func TestBoxedStringValidate(t *testing.T) {
	s := Boxed(
		String().Min(3),
		func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: "hello"}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, "hello", box.V) // Original unchanged
}

func TestBoxedStringValidateFailure(t *testing.T) {
	s := Boxed(
		String().Min(5),
		func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: "hi"} // too short
	errs := s.Validate(&box)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "hi", box.V) // Original unchanged
}

func TestBoxedBoolValidate(t *testing.T) {
	s := Boxed(
		Bool(),
		func(b BoolBox, ctx Ctx) (bool, error) { return b.Value, nil },
		func(v bool, ctx Ctx) (BoolBox, error) { return BoolBox{Value: v}, nil },
	)

	box := BoolBox{Value: true}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, true, box.Value) // Original unchanged
}

func TestBoxedIntValidate(t *testing.T) {
	s := Boxed(
		Int().GT(0),
		func(b IntBox, ctx Ctx) (int, error) { return b.Value, nil },
		func(v int, ctx Ctx) (IntBox, error) { return IntBox{Value: v}, nil },
	)

	box := IntBox{Value: 42}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, 42, box.Value) // Original unchanged
}

func TestBoxedIntValidateFailure(t *testing.T) {
	s := Boxed(
		Int().GT(0),
		func(b IntBox, ctx Ctx) (int, error) { return b.Value, nil },
		func(v int, ctx Ctx) (IntBox, error) { return IntBox{Value: v}, nil },
	)

	box := IntBox{Value: -1} // violates GT(0)
	errs := s.Validate(&box)
	assert.NotEmpty(t, errs)
	assert.Equal(t, -1, box.Value) // Original unchanged
}

func TestBoxedFloat64Validate(t *testing.T) {
	s := Boxed(
		Float64().GT(0),
		func(b Float64Box, ctx Ctx) (float64, error) { return b.Value, nil },
		func(v float64, ctx Ctx) (Float64Box, error) { return Float64Box{Value: v}, nil },
	)

	box := Float64Box{Value: 3.14}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, 3.14, box.Value) // Original unchanged
}

func TestBoxedTimeValidate(t *testing.T) {
	s := Boxed(
		Time(),
		func(b TimeBox, ctx Ctx) (time.Time, error) { return b.Value, nil },
		func(v time.Time, ctx Ctx) (TimeBox, error) { return TimeBox{Value: v}, nil },
	)

	timestamp := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	box := TimeBox{Value: timestamp}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, timestamp, box.Value) // Original unchanged
}

// ============================================================================
// 2. Primitive Type Boxing (interface box)
// ============================================================================

func TestBoxedStringValuerValidate(t *testing.T) {
	s := Boxed(
		String().Min(3),
		func(b StringValuer, ctx Ctx) (string, error) { return b.Value() },
		func(s string, ctx Ctx) (StringValuer, error) { return myStringValuer{v: s}, nil },
	)

	var valuer StringValuer = myStringValuer{v: "hello"}
	errs := s.Validate(&valuer)
	assert.Empty(t, errs)
	val, _ := valuer.Value()
	assert.Equal(t, "hello", val) // Original unchanged
}

func TestBoxedStringValuerValidateFailure(t *testing.T) {
	s := Boxed(
		String().Min(5),
		func(b StringValuer, ctx Ctx) (string, error) { return b.Value() },
		func(s string, ctx Ctx) (StringValuer, error) { return myStringValuer{v: s}, nil },
	)

	var valuer StringValuer = myStringValuer{v: "hi"} // too short
	errs := s.Validate(&valuer)
	assert.NotEmpty(t, errs)
	val, _ := valuer.Value()
	assert.Equal(t, "hi", val) // Original unchanged
}

func TestBoxedIntValuerValidate(t *testing.T) {
	s := Boxed(
		Int().GT(0),
		func(b IntValuer, ctx Ctx) (int, error) { return b.Value() },
		func(v int, ctx Ctx) (IntValuer, error) { return myIntValuer{v: v}, nil },
	)

	var valuer IntValuer = myIntValuer{v: 42}
	errs := s.Validate(&valuer)
	assert.Empty(t, errs)
	val, _ := valuer.Value()
	assert.Equal(t, 42, val) // Original unchanged
}

func TestBoxedIntValuerValidateFailure(t *testing.T) {
	s := Boxed(
		Int().GT(0),
		func(b IntValuer, ctx Ctx) (int, error) { return b.Value() },
		func(v int, ctx Ctx) (IntValuer, error) { return myIntValuer{v: v}, nil },
	)

	var valuer IntValuer = myIntValuer{v: -1} // violates GT(0)
	errs := s.Validate(&valuer)
	assert.NotEmpty(t, errs)
	val, _ := valuer.Value()
	assert.Equal(t, -1, val) // Original unchanged
}

// ============================================================================
// 3. Complex Type Boxing
// ============================================================================

func TestBoxedSliceValidate(t *testing.T) {
	s := Boxed(
		Slice(String().Min(1)),
		func(b SliceBox, ctx Ctx) ([]string, error) { return b.Value, nil },
		func(v []string, ctx Ctx) (SliceBox, error) { return SliceBox{Value: v}, nil },
	)

	box := SliceBox{Value: []string{"hello", "world"}}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, []string{"hello", "world"}, box.Value) // Original unchanged
}

func TestBoxedSliceValidateFailure(t *testing.T) {
	s := Boxed(
		Slice(String().Min(5)),
		func(b SliceBox, ctx Ctx) ([]string, error) { return b.Value, nil },
		func(v []string, ctx Ctx) (SliceBox, error) { return SliceBox{Value: v}, nil },
	)

	box := SliceBox{Value: []string{"hi"}} // too short
	errs := s.Validate(&box)
	assert.NotEmpty(t, errs)
	assert.Equal(t, []string{"hi"}, box.Value) // Original unchanged
}

func TestBoxedStructValidate(t *testing.T) {
	s := Boxed(
		Struct(Shape{
			"Id":   String().Min(1),
			"Name": String().Min(1),
		}),
		func(b UserBox, ctx Ctx) (BoxedUser, error) { return b.Value, nil },
		func(u BoxedUser, ctx Ctx) (UserBox, error) { return UserBox{Value: u}, nil },
	)

	box := UserBox{Value: BoxedUser{Id: "1", Name: "John Doe"}}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, BoxedUser{Id: "1", Name: "John Doe"}, box.Value) // Original unchanged
}

func TestBoxedStructValidateFailure(t *testing.T) {
	s := Boxed(
		Struct(Shape{
			"Id":   String().Min(1),
			"Name": String().Min(5), // Name must be at least 5 chars
		}),
		func(b UserBox, ctx Ctx) (BoxedUser, error) { return b.Value, nil },
		func(u BoxedUser, ctx Ctx) (UserBox, error) { return UserBox{Value: u}, nil },
	)

	box := UserBox{Value: BoxedUser{Id: "1", Name: "Joe"}} // Name too short
	errs := s.Validate(&box)
	assert.NotEmpty(t, errs)
	assert.Equal(t, BoxedUser{Id: "1", Name: "Joe"}, box.Value) // Original unchanged
}

func TestBoxedSliceValuerValidate(t *testing.T) {
	s := Boxed(
		Slice(String().Min(1)),
		func(b SliceValuer, ctx Ctx) ([]string, error) { return b.Value() },
		func(v []string, ctx Ctx) (SliceValuer, error) { return mySliceValuer{v: v}, nil },
	)

	var valuer SliceValuer = mySliceValuer{v: []string{"hello", "world"}}
	errs := s.Validate(&valuer)
	assert.Empty(t, errs)
	val, _ := valuer.Value()
	assert.Equal(t, []string{"hello", "world"}, val) // Original unchanged
}

// ============================================================================
// 4. Error Handling
// ============================================================================

func TestBoxedUnboxErrorStruct(t *testing.T) {
	s := Boxed(
		String().Min(3),
		func(b StringBox, ctx Ctx) (string, error) {
			if b.V == "" {
				return "", errors.New("cannot unbox empty string")
			}
			return b.V, nil
		},
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: ""}
	errs := s.Validate(&box)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "", box.V) // Original unchanged
}

func TestBoxedUnboxErrorInterface(t *testing.T) {
	s := Boxed(
		String().Min(3),
		func(b StringValuer, ctx Ctx) (string, error) { return b.Value() },
		func(s string, ctx Ctx) (StringValuer, error) { return errorStringValuer{v: s}, nil },
	)

	var valuer StringValuer = errorStringValuer{v: "hello"}
	errs := s.Validate(&valuer)
	assert.NotEmpty(t, errs)
	val, _ := valuer.Value()
	assert.Equal(t, "", val) // ErrorStringValuer should return an empty string
}

// ============================================================================
// 5. Real-World Patterns
// ============================================================================

func TestBoxedNullablePattern(t *testing.T) {
	s := Boxed(
		String().Min(3),
		func(ns NullString, ctx Ctx) (string, error) {
			if !ns.Valid {
				return "", errors.New("null string is not valid")
			}
			return ns.String, nil
		},
		func(s string, ctx Ctx) (NullString, error) {
			return NullString{String: s, Valid: true}, nil
		},
	)

	// Valid nullable string
	ns := NullString{String: "hello", Valid: true}
	errs := s.Validate(&ns)
	assert.Empty(t, errs)
	assert.Equal(t, "hello", ns.String) // Original unchanged
	assert.Equal(t, true, ns.Valid)     // Original unchanged

	// Invalid nullable string (Valid = false)
	ns2 := NullString{String: "hello", Valid: false}
	errs2 := s.Validate(&ns2)
	assert.NotEmpty(t, errs2)
	assert.Equal(t, false, ns2.Valid) // Original unchanged
}

func TestBoxedNullablePatternValidationFailure(t *testing.T) {
	s := Boxed(
		String().Min(5),
		func(ns NullString, ctx Ctx) (string, error) {
			if !ns.Valid {
				return "", errors.New("null string is not valid")
			}
			return ns.String, nil
		},
		func(s string, ctx Ctx) (NullString, error) {
			return NullString{String: s, Valid: true}, nil
		},
	)

	// Valid but too short
	ns := NullString{String: "hi", Valid: true}
	errs := s.Validate(&ns)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "hi", ns.String) // Original unchanged
	assert.Equal(t, true, ns.Valid)  // Original unchanged
}

func TestBoxedValuerLikePattern(t *testing.T) {
	// Similar to database/sql driver.Valuer pattern
	s := Boxed(
		String().Min(3),
		func(b StringValuer, ctx Ctx) (string, error) { return b.Value() },
		func(s string, ctx Ctx) (StringValuer, error) { return myStringValuer{v: s}, nil },
	)

	var valuer StringValuer = myStringValuer{v: "hello world"}
	errs := s.Validate(&valuer)
	assert.Empty(t, errs)
	val, _ := valuer.Value()
	assert.Equal(t, "hello world", val) // Original unchanged
}

// ============================================================================
// 6. Catch Functionality
// ============================================================================

func TestBoxedStringWithCatch(t *testing.T) {
	s := Boxed(
		String().Min(3).Catch("caught"),
		func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: "x"} // too short, should trigger catch
	errs := s.Validate(&box)
	assert.Empty(t, errs)            // Catch should suppress errors
	assert.Equal(t, "caught", box.V) // Catch value should propagate back to box
}

func TestBoxedStringWithCatchSuccess(t *testing.T) {
	s := Boxed(
		String().Min(3).Catch("caught"),
		func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: "hello"} // valid, should not trigger catch
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, "hello", box.V) // Original unchanged
}

func TestBoxedIntWithCatch(t *testing.T) {
	s := Boxed(
		Int().GT(0).Catch(42),
		func(b IntBox, ctx Ctx) (int, error) { return b.Value, nil },
		func(v int, ctx Ctx) (IntBox, error) { return IntBox{Value: v}, nil },
	)

	box := IntBox{Value: -1} // violates GT(0), should trigger catch
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, 42, box.Value) // Catch value should propagate back to box
}

func TestBoxedStringValuerWithCatch(t *testing.T) {
	s := Boxed(
		String().Min(5).Catch("caught"),
		func(b StringValuer, ctx Ctx) (string, error) { return b.Value() },
		func(s string, ctx Ctx) (StringValuer, error) { return myStringValuer{v: s}, nil },
	)

	var valuer StringValuer = myStringValuer{v: "hi"} // too short, should trigger catch
	errs := s.Validate(&valuer)
	assert.Empty(t, errs)
	val, _ := valuer.Value()
	assert.Equal(t, "caught", val) // Catch value should propagate back to valuer
}

func TestBoxedSliceWithInnerCatch(t *testing.T) {
	// Test Catch on the inner string schema within a slice
	s := Boxed(
		Slice(String().Min(5).Catch("caught")),
		func(b SliceBox, ctx Ctx) ([]string, error) { return b.Value, nil },
		func(v []string, ctx Ctx) (SliceBox, error) { return SliceBox{Value: v}, nil },
	)

	box := SliceBox{Value: []string{"hi"}} // element too short, should trigger catch on inner schema
	errs := s.Validate(&box)
	assert.Empty(t, errs)                          // Catch should suppress errors
	assert.Equal(t, []string{"caught"}, box.Value) // Catch value should propagate back to box
}

// ============================================================================
// 7. Pointer Schema Boxing
// ============================================================================

type StringPtrBox struct {
	Value *string
}

func TestBoxedPtrStringValidate(t *testing.T) {
	s := Boxed(
		Ptr(String().Min(3)),
		func(b StringPtrBox, ctx Ctx) (*string, error) { return b.Value, nil },
		func(s *string, ctx Ctx) (StringPtrBox, error) { return StringPtrBox{Value: s}, nil },
	)

	str := "hello"
	box := StringPtrBox{Value: &str}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, "hello", *box.Value)
}

func TestBoxedPtrStringNil(t *testing.T) {
	s := Boxed(
		Ptr(String().Min(3)),
		func(b StringPtrBox, ctx Ctx) (*string, error) { return b.Value, nil },
		func(s *string, ctx Ctx) (StringPtrBox, error) { return StringPtrBox{Value: s}, nil },
	)

	box := StringPtrBox{Value: nil}
	errs := s.Validate(&box)
	assert.Empty(t, errs) // nil is valid for optional pointer
}

func TestBoxedPtrStringNotNil(t *testing.T) {
	s := Boxed(
		Ptr(String().Min(3)).NotNil(),
		func(b StringPtrBox, ctx Ctx) (*string, error) { return b.Value, nil },
		func(s *string, ctx Ctx) (StringPtrBox, error) { return StringPtrBox{Value: s}, nil },
	)

	box := StringPtrBox{Value: nil}
	errs := s.Validate(&box)
	assert.NotEmpty(t, errs) // nil is invalid when NotNil is required
}

func TestBoxedPtrStringValidateFailure(t *testing.T) {
	s := Boxed(
		Ptr(String().Min(5)),
		func(b StringPtrBox, ctx Ctx) (*string, error) { return b.Value, nil },
		func(s *string, ctx Ctx) (StringPtrBox, error) { return StringPtrBox{Value: s}, nil },
	)

	str := "hi"
	box := StringPtrBox{Value: &str} // too short
	errs := s.Validate(&box)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "hi", *box.Value) // Original unchanged
}

type IntPtrBox struct {
	Value *int
}

func TestBoxedPtrIntValidate(t *testing.T) {
	s := Boxed(
		Ptr(Int().GT(0)),
		func(b IntPtrBox, ctx Ctx) (*int, error) { return b.Value, nil },
		func(v *int, ctx Ctx) (IntPtrBox, error) { return IntPtrBox{Value: v}, nil },
	)

	val := 42
	box := IntPtrBox{Value: &val}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, 42, *box.Value)
}

func TestBoxedPtrIntNil(t *testing.T) {
	s := Boxed(
		Ptr(Int().GT(0)),
		func(b IntPtrBox, ctx Ctx) (*int, error) { return b.Value, nil },
		func(v *int, ctx Ctx) (IntPtrBox, error) { return IntPtrBox{Value: v}, nil },
	)

	box := IntPtrBox{Value: nil}
	errs := s.Validate(&box)
	assert.Empty(t, errs) // nil is valid for optional pointer
}

// ============================================================================
// 8. Transform Tests
// ============================================================================

func TestBoxedStringWithTrim(t *testing.T) {
	s := Boxed(
		String().Trim().Min(3),
		func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: "  hello  "}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, "hello", box.V) // Trim transform should propagate back to box
}

func TestBoxedStringWithTrimValuer(t *testing.T) {
	s := Boxed(
		String().Trim().Min(3),
		func(b StringValuerBox, ctx Ctx) (string, error) { return b.Value(), nil },
		func(s string, ctx Ctx) (StringValuerBox, error) { return &StringBox{V: s}, nil },
	)

	var box StringValuerBox = &StringBox{V: "  hello  "}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	x := box.Value()
	assert.Equal(t, "hello", x) // Trim transform should propagate back to box
}

func TestBoxedStringWithTransform(t *testing.T) {
	s := Boxed(
		String().Min(3).Transform(func(val *string, ctx Ctx) error {
			*val = strings.ToUpper(*val)
			return nil
		}),
		func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: "hello"}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, "HELLO", box.V) // Transform should propagate back to box
}

func TestBoxedIntWithTransform(t *testing.T) {
	s := Boxed(
		Int().GT(0).Transform(func(val *int, ctx Ctx) error {
			*val = *val * 2
			return nil
		}),
		func(b IntBox, ctx Ctx) (int, error) { return b.Value, nil },
		func(v int, ctx Ctx) (IntBox, error) { return IntBox{Value: v}, nil },
	)

	box := IntBox{Value: 5}
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, 10, box.Value) // Transform should propagate back to box
}

// ============================================================================
// 9. Default Value Tests
// ============================================================================

func TestBoxedStringWithDefault(t *testing.T) {
	s := Boxed(
		String().Default("default").Min(3),
		func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: ""} // zero value, should use default
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, "default", box.V) // Default value should propagate back to box
}

func TestBoxedStringWithDefaultNonZero(t *testing.T) {
	s := Boxed(
		String().Default("default").Min(3),
		func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: "hello"} // non-zero value, should not use default
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, "hello", box.V) // Original unchanged
}

func TestBoxedIntWithDefault(t *testing.T) {
	s := Boxed(
		Int().Default(42).GT(0),
		func(b IntBox, ctx Ctx) (int, error) { return b.Value, nil },
		func(v int, ctx Ctx) (IntBox, error) { return IntBox{Value: v}, nil },
	)

	box := IntBox{Value: 0} // zero value, should use default
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, 42, box.Value) // Default value should propagate back to box
}

func TestBoxedStringValuerWithDefault(t *testing.T) {
	s := Boxed(
		String().Default("default").Min(3),
		func(b StringValuer, ctx Ctx) (string, error) { return b.Value() },
		func(s string, ctx Ctx) (StringValuer, error) { return myStringValuer{v: s}, nil },
	)

	var valuer StringValuer = myStringValuer{v: ""} // zero value, should use default
	errs := s.Validate(&valuer)
	assert.Empty(t, errs)
	val, _ := valuer.Value()
	assert.Equal(t, "default", val) // Default value should propagate back to valuer
}

// ============================================================================
// 10. Required Tests
// ============================================================================

func TestBoxedStringRequired(t *testing.T) {
	s := Boxed(
		String().Required().Min(3),
		func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: ""} // zero value, should fail required
	errs := s.Validate(&box)
	assert.NotEmpty(t, errs)
	assert.Equal(t, "", box.V) // Original unchanged
}

func TestBoxedStringRequiredValid(t *testing.T) {
	s := Boxed(
		String().Required().Min(3),
		func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: "hello"} // valid value
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, "hello", box.V) // Original unchanged
}

func TestBoxedStringOptional(t *testing.T) {
	s := Boxed(
		String().Optional().Min(3),
		func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: ""} // zero value, should be valid for optional
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, "", box.V) // Original unchanged
}

func TestBoxedIntRequired(t *testing.T) {
	s := Boxed(
		Int().Required().GT(0),
		func(b IntBox, ctx Ctx) (int, error) { return b.Value, nil },
		func(v int, ctx Ctx) (IntBox, error) { return IntBox{Value: v}, nil },
	)

	box := IntBox{Value: 0} // zero value, should fail required
	errs := s.Validate(&box)
	assert.NotEmpty(t, errs)
	assert.Equal(t, 0, box.Value) // Original unchanged
}

func TestBoxedIntRequiredValid(t *testing.T) {
	s := Boxed(
		Int().Required().GT(0),
		func(b IntBox, ctx Ctx) (int, error) { return b.Value, nil },
		func(v int, ctx Ctx) (IntBox, error) { return IntBox{Value: v}, nil },
	)

	box := IntBox{Value: 42} // valid value
	errs := s.Validate(&box)
	assert.Empty(t, errs)
	assert.Equal(t, 42, box.Value) // Original unchanged
}

func TestBoxedStringRequiredWithCatch(t *testing.T) {
	s := Boxed(
		String().Required().Min(3).Catch("caught"),
		func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
		func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
	)

	box := StringBox{V: ""} // zero value, should trigger catch
	errs := s.Validate(&box)
	assert.Empty(t, errs)            // Catch should suppress required error
	assert.Equal(t, "caught", box.V) // Catch value should propagate back to box
}

// ============================================================================
// 11. Boxed Schema Inside Other Schemas
// ============================================================================

type ContainerStruct struct {
	BoxedField StringBox
	OtherField string
}

func TestBoxedSchemaInsideStruct(t *testing.T) {
	s := Struct(Shape{
		"BoxedField": Boxed(
			String().Min(3),
			func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
			func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
		),
		"OtherField": String().Min(1),
	})

	container := ContainerStruct{
		BoxedField: StringBox{V: "hello"},
		OtherField: "test",
	}
	errs := s.Validate(&container)
	assert.Empty(t, errs)
	assert.Equal(t, "hello", container.BoxedField.V)
	assert.Equal(t, "test", container.OtherField)
}

func TestBoxedSchemaInsideStructWithCatch(t *testing.T) {
	s := Struct(Shape{
		"BoxedField": Boxed(
			String().Min(5).Catch("caught"),
			func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
			func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
		),
		"OtherField": String().Min(1),
	})

	container := ContainerStruct{
		BoxedField: StringBox{V: "hi"}, // too short, should trigger catch
		OtherField: "test",
	}
	errs := s.Validate(&container)
	assert.Empty(t, errs)                             // Catch should suppress errors
	assert.Equal(t, "caught", container.BoxedField.V) // Catch value should propagate back
	assert.Equal(t, "test", container.OtherField)
}

func TestBoxedSchemaInsideStructWithTransform(t *testing.T) {
	s := Struct(Shape{
		"BoxedField": Boxed(
			String().Min(3).Transform(func(val *string, ctx Ctx) error {
				*val = strings.ToUpper(*val)
				return nil
			}),
			func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
			func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
		),
		"OtherField": String().Min(1),
	})

	container := ContainerStruct{
		BoxedField: StringBox{V: "hello"},
		OtherField: "test",
	}
	errs := s.Validate(&container)
	assert.Empty(t, errs)
	assert.Equal(t, "HELLO", container.BoxedField.V) // Transform should propagate back
	assert.Equal(t, "test", container.OtherField)
}

func TestBoxedSchemaInsideStructValidationFailure(t *testing.T) {
	s := Struct(Shape{
		"BoxedField": Boxed(
			String().Min(5),
			func(b StringBox, ctx Ctx) (string, error) { return b.V, nil },
			func(s string, ctx Ctx) (StringBox, error) { return StringBox{V: s}, nil },
		),
		"OtherField": String().Min(1),
	})

	container := ContainerStruct{
		BoxedField: StringBox{V: "hi"}, // too short
		OtherField: "test",
	}
	errs := s.Validate(&container)
	assert.NotEmpty(t, errs)                      // Should have validation error
	assert.Equal(t, "hi", container.BoxedField.V) // Original unchanged on failure
	assert.Equal(t, "test", container.OtherField)
}

type ValuerBox interface {
	Value() ([]string, error)
}

type myValuerBox struct {
	v []string
}

func (m *myValuerBox) Value() ([]string, error) {
	return m.v, nil
}

type ContainerWithSlice struct {
	BoxedSlice ValuerBox
	OtherField string
}

func TestBoxedSchemaInsideStructWithSlice(t *testing.T) {
	s := Struct(Shape{
		"BoxedSlice": Boxed(
			Slice(String().Min(10).Catch("xyz")),
			func(b ValuerBox, ctx Ctx) ([]string, error) { return b.Value() },
			func(v []string, ctx Ctx) (ValuerBox, error) {
				var x ValuerBox = &myValuerBox{v: v}
				return x, nil
			},
		),
		"OtherField": String().Min(1),
	})

	container := ContainerWithSlice{
		BoxedSlice: &myValuerBox{v: []string{"hello", "world"}},
		OtherField: "test",
	}
	errs := s.Validate(&container)
	assert.Empty(t, errs)
	v, _ := container.BoxedSlice.Value()
	assert.Equal(t, []string{"xyz", "xyz"}, v)
	assert.Equal(t, "test", container.OtherField)
}

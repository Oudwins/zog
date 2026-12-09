package conf

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBoolCoercer(t *testing.T) {
	var b any
	var err error
	b, err = Coercers.Bool(true)
	assert.True(t, b.(bool))
	assert.Nil(t, err)
	b, err = Coercers.Bool("true")
	assert.True(t, b.(bool))
	assert.Nil(t, err)
	b, err = Coercers.Bool("on")
	assert.True(t, b.(bool))
	assert.Nil(t, err)
	b, err = Coercers.Bool(1)
	assert.True(t, b.(bool))
	assert.Nil(t, err)
	b, err = Coercers.Bool("off")
	assert.False(t, b.(bool))
	assert.Nil(t, err)
	b, err = Coercers.Bool(0)
	assert.False(t, b.(bool))
	assert.Nil(t, err)
	b, err = Coercers.Bool(false)
	assert.False(t, b.(bool))
	assert.Nil(t, err)
}

func TestBoolCoercerIntegers(t *testing.T) {
	tests := []struct {
		input any
		want  bool
	}{
		{int(0), false}, {int(1), true},
		{int8(0), false}, {int8(1), true},
		{int16(0), false}, {int16(1), true},
		{int32(0), false}, {int32(1), true},
		{int64(0), false}, {int64(1), true},
		{uint(0), false}, {uint(1), true},
		{uint8(0), false}, {uint8(1), true},
		{uint16(0), false}, {uint16(1), true},
		{uint32(0), false}, {uint32(1), true},
		{uint64(0), false}, {uint64(1), true},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("%T/%v", test.input, test.input), func(t *testing.T) {
			got, err := Coercers.Bool(test.input)
			assert.NoError(t, err)
			assert.Equal(t, test.want, got)
		})
	}

	invalid := []any{
		int(-1), int(2), int(math.MinInt), int(math.MaxInt),
		int8(-1), int8(2), int8(math.MinInt8), int8(math.MaxInt8),
		int16(-1), int16(2), int16(math.MinInt16), int16(math.MaxInt16),
		int32(-1), int32(2), int32(math.MinInt32), int32(math.MaxInt32),
		int64(-1), int64(2), int64(math.MinInt64), int64(math.MaxInt64),
		uint(2), uint(math.MaxUint),
		uint8(2), uint8(math.MaxUint8),
		uint16(2), uint16(math.MaxUint16),
		uint32(2), uint32(math.MaxUint32),
		uint64(2), uint64(math.MaxUint64),
	}
	for _, input := range invalid {
		t.Run(fmt.Sprintf("%T/%v", input, input), func(t *testing.T) {
			got, err := Coercers.Bool(input)
			assert.Error(t, err)
			assert.Nil(t, got)
		})
	}
}

func TestStringCoercer(t *testing.T) {
	tests := []struct {
		input any
		want  string
	}{
		{input: "hello", want: "hello"},
		{input: 123, want: "123"},
		{input: true, want: "true"},
		{input: 1.23, want: "1.23"},
		{input: []any{"hello"}, want: "[hello]"},
		{input: []int{1, 2, 3}, want: "[1 2 3]"},
		{input: time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC), want: "2022-01-01 00:00:00 +0000 UTC"},
	}
	var s any
	var err error
	for _, test := range tests {
		s, err = Coercers.String(test.input)
		assert.Equal(t, test.want, s)
		assert.Nil(t, err)
	}
}

func TestIntCoercer(t *testing.T) {
	var i any
	var err error
	tests := []struct {
		input any
		want  int
		err   bool
	}{
		{input: 123, want: 123},
		{input: "123", want: 123},
		{input: 1.23, want: 1},
		{input: true, want: 1},
		{input: "x", err: true},
		{input: int64(123), want: 123},
		{input: int32(123), want: 123},
		{input: int16(123), want: 123},
		{input: int8(123), want: 123},
		{input: uint64(123), want: 123},
		{input: uint32(123), want: 123},
		{input: uint16(123), want: 123},
		{input: uint8(123), want: 123},
	}
	for _, test := range tests {
		i, err = Coercers.Int(test.input)
		if test.err {
			assert.NotNil(t, err)
		} else {
			assert.Nil(t, err)
			assert.Equal(t, test.want, i.(int))
		}
	}
}

func TestUintCoercer(t *testing.T) {
	var u any
	var err error
	tests := []struct {
		input any
		want  uint
		err   bool
	}{
		{input: 123, want: uint(123)},
		{input: "123", want: uint(123)},
		{input: 1.23, want: uint(1)},
		{input: true, want: uint(1)},
		{input: false, want: uint(0)},
		{input: "x", err: true},
		{input: int64(123), want: uint(123)},
		{input: int32(123), want: uint(123)},
		{input: int16(123), want: uint(123)},
		{input: int8(123), want: uint(123)},
		{input: uint64(123), want: uint(123)},
		{input: uint32(123), want: uint(123)},
		{input: uint16(123), want: uint(123)},
		{input: uint8(123), want: uint(123)},
		{input: uint(123), want: uint(123)},
		{input: -123, err: true},
		{input: "-123", err: true},
	}
	for _, test := range tests {
		u, err = Coercers.Uint(test.input)
		if test.err {
			assert.NotNil(t, err, "input: %v, output: %v, error: %v", test.input, u, err)
		} else {
			assert.Nil(t, err)
			assert.Equal(t, test.want, u.(uint))
		}
	}
}

func TestFloat64Coercer(t *testing.T) {
	var f any
	var err error
	tests := []struct {
		input any
		want  float64
		err   bool
	}{
		{input: 123, want: 123.00},
		{input: "123", want: 123.00},
		{input: 1.23, want: 1.23},
		{input: "x", err: true},
	}

	for _, test := range tests {
		f, err = Coercers.Float64(test.input)
		if test.err {
			assert.NotNil(t, err)
		} else {
			assert.Nil(t, err)
			assert.Equal(t, test.want, f.(float64))
		}
	}
}

func TestTimeCoercer(t *testing.T) {
	var out any
	var err error
	now := time.Now()
	tests := []struct {
		input any
		want  time.Time
		err   bool
	}{
		{input: now, want: now},
		{input: "2024-09-09T00:00:00.000Z", want: time.Date(2024, 9, 9, 0, 0, 0, 0, time.UTC)},
		{input: 1.23, err: true},
		{input: 1733007600, want: time.Unix(1733007600, 0)},
	}

	for _, test := range tests {
		out, err = Coercers.Time(test.input)
		if test.err {
			assert.NotNil(t, err)
		} else {
			assert.Nil(t, err)
			assert.Equal(t, test.want, out.(time.Time))
		}
	}
}

func TestSliceCoercer(t *testing.T) {
	var out any
	var err error
	now := time.Now()
	tests := []struct {
		input any
		want  []any
		err   bool
	}{
		{input: now, want: []any{now}},
		{input: "x", want: []any{"x"}},
		{input: 1.23, want: []any{1.23}},
		{input: []any{"x"}, want: []any{"x"}},
	}
	for _, test := range tests {
		out, err = Coercers.Slice(test.input)
		if test.err {
			assert.NotNil(t, err)
		} else {
			assert.Nil(t, err)
			assert.Equal(t, test.want, out)
		}
	}
}

package zog

import (
	"math"
	"strconv"
	"testing"

	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

func assertParses[T Numeric](t *testing.T, s *NumberSchema[T], input any, want T) {
	t.Helper()
	var dest T
	assert.Empty(t, s.Parse(input, &dest), "%T(%v)", input, input)
	assert.Equal(t, want, dest, "%T(%v)", input, input)
}

func assertOverflows[T Numeric](t *testing.T, s *NumberSchema[T], inputs ...any) {
	t.Helper()
	for _, input := range inputs {
		var dest T
		errs := s.Parse(input, &dest)
		if assert.Len(t, errs, 1, "%T(%v) into %T", input, input, dest) {
			assert.Equal(t, zconst.IssueCodeCoerce, errs[0].Code)
		}
		assert.Zero(t, dest)
	}
}

type overflowInt8 int8
type overflowUint8 uint8
type overflowFloat32 float32

func TestIntParseOverflow(t *testing.T) {
	assertParses(t, Int(), float64(math.MinInt), math.MinInt)
	assertOverflows(t, Int(), math.NaN(), math.Inf(1), math.Inf(-1), float64(math.MaxInt+1), float32(math.MaxInt+1), float32(math.NaN()))
}

func TestInt64ParseOverflow(t *testing.T) {
	assertOverflows(t, Int64(), math.NaN(), float64(math.MaxInt64), "9223372036854775808")
}

func TestInt32ParseOverflow(t *testing.T) {
	assertParses(t, Int32(), math.MaxInt32, math.MaxInt32)
	assertParses(t, Int32(), math.MinInt32, math.MinInt32)
	assertOverflows(t, Int32(), int64(math.MaxInt32+1), int64(math.MinInt32-1), "2147483648", math.NaN())
}

func TestIntLikeParseOverflow(t *testing.T) {
	assertParses(t, IntLike[int8](), math.MaxInt8, math.MaxInt8)
	assertParses(t, IntLike[int8](), math.MinInt8, math.MinInt8)
	assertOverflows(t, IntLike[int8](), math.MaxInt8+1, math.MinInt8-1, "300")
	assertOverflows(t, IntLike[int16](), math.MaxInt16+1, math.MinInt16-1)
	assertOverflows(t, IntLike[int32](), int64(math.MaxInt32+1), int64(math.MinInt32-1))
	assertOverflows(t, IntLike[uint8](), math.MaxUint8+1, -1)
	assertParses(t, IntLike[int64](), math.MinInt, math.MinInt)
	assertOverflows(t, IntLike[uint64](), -1)
	assertOverflows(t, IntLike[overflowInt8](), math.MaxInt8+1)
	assertParses(t, IntLike[float64](), 300, 300)
}

func TestUintParseOverflow(t *testing.T) {
	assertParses(t, Uint(), uint64(math.MaxUint), math.MaxUint)
	assertOverflows(t, Uint(), math.NaN(), math.Inf(1), float64(math.MaxUint+1), float32(math.MaxUint+1), float32(math.NaN()), "18446744073709551616")
	if strconv.IntSize == 32 {
		assertOverflows(t, Uint(), int64(math.MaxUint32+1), uint64(math.MaxUint32+1), "4294967296")
	}
}

func TestUintLikeParseOverflow(t *testing.T) {
	assertParses(t, UintLike[uint8](), math.MaxUint8, math.MaxUint8)
	assertOverflows(t, UintLike[uint8](), math.MaxUint8+1, "256")
	assertOverflows(t, UintLike[uint16](), math.MaxUint16+1)
	assertOverflows(t, UintLike[uint32](), int64(math.MaxUint32+1))
	assertParses(t, UintLike[uint64](), uint64(math.MaxUint), math.MaxUint)
	assertOverflows(t, UintLike[int8](), math.MaxInt8+1)
	assertOverflows(t, UintLike[int64](), uint64(math.MaxInt64+1))
	assertOverflows(t, UintLike[overflowUint8](), math.MaxUint8+1)
	assertParses(t, UintLike[float64](), 300, 300)
}

func TestFloat32ParseOverflow(t *testing.T) {
	assertParses(t, Float32(), math.MaxFloat32, math.MaxFloat32)
	assertParses(t, Float32(), math.Inf(1), float32(math.Inf(1)))
	assertOverflows(t, Float32(), 1e300, -1e300, "1e300")
}

func TestFloatLikeParseOverflow(t *testing.T) {
	assertParses(t, FloatLike[overflowFloat32](), 1.5, 1.5)
	assertOverflows(t, FloatLike[overflowFloat32](), 1e300)
}

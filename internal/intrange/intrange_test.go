package intrange

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFits(t *testing.T) {
	tests := []struct {
		bits     uint
		signed   bool
		min, max int64
	}{
		{8, true, math.MinInt8, math.MaxInt8},
		{16, true, math.MinInt16, math.MaxInt16},
		{32, true, math.MinInt32, math.MaxInt32},
		{64, true, math.MinInt64, math.MaxInt64},
		{8, false, 0, math.MaxUint8},
		{16, false, 0, math.MaxUint16},
		{32, false, 0, math.MaxUint32},
		{64, false, 0, math.MaxInt64},
	}
	for _, test := range tests {
		assert.True(t, Fits(test.min, test.bits, test.signed), test)
		assert.True(t, Fits(test.max, test.bits, test.signed), test)
		if test.min != math.MinInt64 {
			assert.False(t, Fits(test.min-1, test.bits, test.signed), test)
		}
		if test.max != math.MaxInt64 {
			assert.False(t, Fits(test.max+1, test.bits, test.signed), test)
		}
	}
}

func TestFitsUint(t *testing.T) {
	tests := []struct {
		bits   uint
		signed bool
		max    uint64
	}{
		{8, true, math.MaxInt8},
		{16, true, math.MaxInt16},
		{32, true, math.MaxInt32},
		{64, true, math.MaxInt64},
		{8, false, math.MaxUint8},
		{16, false, math.MaxUint16},
		{32, false, math.MaxUint32},
		{64, false, math.MaxUint64},
	}
	for _, test := range tests {
		assert.True(t, FitsUint(0, test.bits, test.signed), test)
		assert.True(t, FitsUint(test.max, test.bits, test.signed), test)
		if test.max != math.MaxUint64 {
			assert.False(t, FitsUint(test.max+1, test.bits, test.signed), test)
		}
	}
}

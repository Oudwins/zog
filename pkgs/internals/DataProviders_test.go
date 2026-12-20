package internals

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTryNewAnyDataProviderMaps(t *testing.T) {
	type payload[T any] map[string]T
	for _, tc := range []struct {
		input any
		want  any
	}{
		{map[string]any{"key": "value"}, "value"},
		{payload[any]{"key": "value"}, "value"},
		{map[string]string{"key": "value"}, "value"},
		{payload[string]{"key": "value"}, "value"},
		{map[string]int{"key": 42}, 42},
		{payload[int]{"key": 42}, 42},
		{map[string]float64{"key": 1.5}, 1.5},
		{payload[float64]{"key": 1.5}, 1.5},
		{map[string]bool{"key": true}, true},
		{payload[bool]{"key": true}, true},
	} {
		t.Run(fmt.Sprintf("%T", tc.input), func(t *testing.T) {
			dp, err := TryNewAnyDataProvider(tc.input)
			require.NoError(t, err)
			assert.Equal(t, tc.want, dp.Get("key"))
		})
	}
}

func TestTryNewAnyDataProviderUnsupportedMaps(t *testing.T) {
	type key string
	type value int
	type keys map[key]any
	type values map[string]value
	for _, input := range []any{
		map[key]any{"key": 42}, keys{"key": 42},
		map[string]value{"key": 42}, values{"key": 42},
		map[string]error{"key": nil},
	} {
		t.Run(fmt.Sprintf("%T", input), func(t *testing.T) {
			dp, err := TryNewAnyDataProvider(input)
			require.ErrorContains(t, err, fmt.Sprintf("%T", input))
			assert.Equal(t, &EmptyDataProvider{Underlying: input}, dp)
		})
	}
}

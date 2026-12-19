package zog

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnionRejectsEmptyBranches(t *testing.T) {
	const message = "zog: a union requires at least one branch"
	require.PanicsWithValue(t, message, func() { EXPERIMENTAL_UNION[int]() })
	require.PanicsWithValue(t, message, func() { EXPERIMENTAL_UNION_DYNAMIC(nil) })
}

package zog

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnionRejectsEmptyBranches(t *testing.T) {
	const message = "zog: a union requires at least one branch"
	require.PanicsWithValue(t, message, func() { EXPERIMENTAL_UNION[int](nil) })
	require.PanicsWithValue(t, message, func() { EXPERIMENTAL_UNION_DYNAMIC(nil) })
}

func TestUnionSchemaOptions(t *testing.T) {
	var calls []ZogSchema
	record := func(s ZogSchema) { calls = append(calls, s) }
	s := EXPERIMENTAL_UNION([]SchemaFor[int]{Int().LT(0), Int().GT(10)}, record, record)
	require.Len(t, calls, 2)
	require.Same(t, s, calls[0])
	require.Same(t, s, calls[1])

	var dest int
	require.Empty(t, s.Parse("12", &dest))
	require.Equal(t, 12, dest)
	require.Empty(t, s.Validate(&dest))
	require.Len(t, calls, 2)
}

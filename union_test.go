package zog

import (
	"testing"

	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/require"
)

func TestUnionSchemaOptions(t *testing.T) {
	var calls []ZogSchema
	record := func(s ZogSchema) { calls = append(calls, s) }
	s := EXPERIMENTAL_UNION(Group(Int().LT(0), Int().GT(10)), record, record)
	require.Len(t, calls, 2)
	require.Same(t, s, calls[0])
	require.Same(t, s, calls[1])

	var dest int
	require.Empty(t, s.Parse("12", &dest))
	require.Equal(t, 12, dest)
	require.Empty(t, s.Validate(&dest))
	require.Len(t, calls, 2)
}

func TestUnionEmptyPanics(t *testing.T) {
	require.PanicsWithValue(t, p.PanicEmptyUnion, func() { EXPERIMENTAL_UNION[int](nil) })
	require.PanicsWithValue(t, p.PanicEmptyUnion, func() { EXPERIMENTAL_UNION([]SchemaFor[int]{}) })
}

func TestUnionDynamicEmptyPanics(t *testing.T) {
	require.PanicsWithValue(t, p.PanicEmptyUnion, func() { EXPERIMENTAL_UNION_DYNAMIC(nil) })
	require.PanicsWithValue(t, p.PanicEmptyUnion, func() { EXPERIMENTAL_UNION_DYNAMIC([]ZogSchema{}) })
}

func TestUnionSingleBranch(t *testing.T) {
	s := EXPERIMENTAL_UNION(Group(Int().GT(10)))

	var dest int
	require.Empty(t, s.Parse("12", &dest))
	require.Equal(t, 12, dest)

	errs := s.Parse("5", &dest)
	require.Len(t, errs, 1)
	require.Equal(t, zconst.IssueCodeGT, errs[0].Code)
	require.Equal(t, 12, dest)
}

func TestUnionDynamicSingleBranch(t *testing.T) {
	s := EXPERIMENTAL_UNION_DYNAMIC([]ZogSchema{Int().GT(10)})

	var dest int
	require.Empty(t, s.Parse("12", &dest))
	require.Equal(t, 12, dest)

	errs := s.Parse("5", &dest)
	require.Len(t, errs, 1)
	require.Equal(t, zconst.IssueCodeGT, errs[0].Code)
	require.Equal(t, 12, dest)
}

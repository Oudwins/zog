package zog_test

import (
	"testing"

	z "github.com/Oudwins/zog"
	"github.com/stretchr/testify/require"
)

func TestGroup(t *testing.T) {
	first := z.Int()
	second := z.CustomFunc(func(v *int, _ z.Ctx) bool { return *v > 0 })
	group := z.Group(first, second)
	require.Equal(t, []z.SchemaFor[int]{first, second}, group)
}

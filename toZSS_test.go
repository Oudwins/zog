package zog_test

import (
	"testing"

	z "github.com/Oudwins/zog"
	"github.com/stretchr/testify/require"
)

func TestToZSS(t *testing.T) {
	s := z.Slice(z.Ptr(typedAccount()))
	require.Equal(t, z.EXPERIMENTAL_TO_ZSS[[]*account](s), z.ToZSS(s))
}

func TestToZSSDynamic(t *testing.T) {
	s := z.Struct(z.Shape{"ID": z.Int()})
	require.Equal(t, z.EXPERIMENTAL_TO_ZSS[any](s), z.ToZSS(s))
	nested := z.EXPERIMENTAL_MAP(z.String(), z.Slice(z.Ptr(s)))
	require.Equal(t, z.EXPERIMENTAL_TO_ZSS[any](nested), z.ToZSS(nested))
	require.Equal(t, z.EXPERIMENTAL_TO_ZSS[account](s), z.ToZSS(z.Bind[account](s)))
}

package zog_test

import (
	z "github.com/Oudwins/zog"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestValidateStructTyped(t *testing.T) {
	dest := account{ID: 1, Home: address{"Porto"}, Past: []*address{{""}}}
	issues := typedAccount().Validate(&dest)
	require.Len(t, issues, 1)
	require.Contains(t, z.Issues.Flatten(issues), "past[0].city")
	dest.Past[0].City = "Madrid"
	require.Empty(t, typedAccount().Validate(&dest))
}

func TestValidateStructTypedHelpers(t *testing.T) {
	id := z.Struct(accountShape{ID: z.Int().Required()})
	home := accountShape{Home: z.Struct(addressShape{City: z.String().Required()})}
	dest := account{ID: 1}
	for _, schema := range []*z.StructSchema[account]{id.Extend(home), id.Merge(z.Struct(home))} {
		require.NotEmpty(t, schema.Validate(&dest))
		require.Empty(t, schema.Pick("ID").Validate(&dest))
		require.Empty(t, schema.Omit("Home").Validate(&dest))
	}
}

func TestValidateStructTypedProcessors(t *testing.T) {
	s := z.Struct(accountShape{}).Transform(func(v any, ctx z.Ctx) error { v.(*account).ID++; return nil }).
		Test(z.TestFunc("id", func(v any, ctx z.Ctx) bool { return v.(*account).ID == 3 })).
		TestFunc(func(v any, ctx z.Ctx) bool { return v.(*account).ID > 1 })
	dest := account{}
	require.Len(t, s.Validate(&dest), 2)
	dest.ID = 2
	require.Empty(t, s.Validate(&dest))

	derived := s.Pick("ID").TestFunc(func(any, z.Ctx) bool { return false })
	s.TestFunc(func(any, z.Ctx) bool { return true })
	require.Len(t, derived.Validate(&account{ID: 2}), 1)
}

func TestValidateStructTypedCatchIsLocalToField(t *testing.T) {
	home := z.Struct(addressShape{}).TestFunc(func(any, z.Ctx) bool { return true }).
		TestFunc(func(any, z.Ctx) bool { return false })
	s := z.Struct(accountShape{ID: z.Int().GT(5).Catch(10), Home: home})
	dest := account{ID: 1}
	issues := s.Validate(&dest)
	require.Equal(t, 10, dest.ID)
	require.Contains(t, z.Issues.Flatten(issues), "home")
}

func TestValidateStructTypedRecursive(t *testing.T) {
	v := treeNode{Name: "a", Next: &treeNode{}}
	require.NotEmpty(t, treeSchema().Validate(&v))
	v.Next.Name = "b"
	require.Empty(t, treeSchema().Validate(&v))
}

func TestValidateExperimentalRecursiveUnion(t *testing.T) {
	s := treeUnion()
	v := treeNode{Next: &treeNode{}}
	require.NotEmpty(t, s.Validate(&v))
	v.Next.Name = "leaf"
	require.Empty(t, s.Validate(&v))
}

func TestValidateStructTypedRecursiveUpdater(t *testing.T) {
	s := z.EXPERIMENTAL_RECURSIVE(func(self z.StructSelf[treeNode]) *z.StructSchema[treeNode] {
		child := self(func(s *z.StructSchema[treeNode]) *z.StructSchema[treeNode] {
			return s.Extend(treeNodeShape{Name: z.String().Required()})
		})
		return z.Struct(treeNodeShape{Next: z.Ptr(child)})
	})
	v := treeNode{Next: &treeNode{}}
	require.Contains(t, z.Issues.Flatten(s.Validate(&v)), "Next.Name")
	v.Next.Name = "leaf"
	require.Empty(t, s.Validate(&v))
}

func TestValidateRecursivePointerSelf(t *testing.T) {
	s := treePointer()
	v := &treeNode{Next: &treeNode{Name: "x"}}
	require.Contains(t, z.Issues.Flatten(s.Validate(&v)), "Next.Name")
	v.Next.Name = "leaf"
	require.Empty(t, s.Validate(&v))
}

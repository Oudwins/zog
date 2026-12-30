package zog_test

import (
	"strings"
	"testing"

	z "github.com/Oudwins/zog"
	"github.com/Oudwins/zog/parsers/zjson"
	"github.com/stretchr/testify/require"
)

type address struct {
	City string `zog:"city" json:"town"`
}

type addressShape struct {
	z.ZShapeFor[address]
	City z.SchemaFor[string]
}

type account struct {
	ID   int        `zog:"id"`
	Home address    `zog:"home"`
	Past []*address `zog:"past"`
}

type accountShape struct {
	z.ZShapeFor[account]
	ID   z.SchemaFor[int]
	Home z.SchemaFor[address]
	Past z.SchemaFor[[]*address]
}

func typedAccount() *z.StructSchema[account] {
	a := z.Struct(addressShape{City: z.String().Trim().Required()}).Strict()
	return z.Struct(accountShape{ID: z.Int().Required(), Home: a, Past: z.Slice(z.Ptr(a).NotNil()).Min(1)}).Strict()
}

func TestStructTyped(t *testing.T) {
	var dest account
	input := map[string]any{"id": "9", "home": map[string]any{"city": " Lima "}, "past": []any{map[string]any{"city": "Paris"}}}
	require.Empty(t, typedAccount().Parse(input, &dest))
	require.Equal(t, account{ID: 9, Home: address{"Lima"}, Past: []*address{{"Paris"}}}, dest)
}

func TestStructTypedStrict(t *testing.T) {
	data, issue := zjson.Decode(strings.NewReader(`{"town":"Riga","extra":true}`))
	require.Nil(t, issue)
	var dest address
	s := z.Struct(addressShape{City: z.String()}).Strict()
	issues := s.Parse(data, &dest)
	require.Equal(t, "Riga", dest.City)
	require.Len(t, issues, 1)
	require.Equal(t, "unrecognized keys: [extra]", issues[0].Message)
}

func TestStructTypedNestedJSONTags(t *testing.T) {
	data, issue := zjson.Decode(strings.NewReader(`{"id":9,"home":{"town":"Lima"},"past":[{"town":"Paris"},{"city":"Rome"}]}`))
	require.Nil(t, issue)
	var dest account
	issues := typedAccount().Parse(data, &dest)
	require.Equal(t, account{ID: 9, Home: address{"Lima"}, Past: []*address{{"Paris"}, {}}}, dest)
	require.Equal(t, map[string][]string{
		"past[1].town": {"is required"},
		"past[1]":      {"unrecognized keys: [city]"},
	}, z.Issues.Flatten(issues))
}

func TestStructTypedPick(t *testing.T) {
	s := typedAccount()
	var dest account
	require.Empty(t, s.Pick("ID").Parse(map[string]any{"id": "12"}, &dest))
	require.Equal(t, 12, dest.ID)
	require.NotEmpty(t, s.Parse(map[string]any{"id": "12"}, &dest))
}

func TestStructTypedOmit(t *testing.T) {
	var dest account
	require.Empty(t, typedAccount().Omit("Home", "Past").Parse(map[string]any{"id": 12}, &dest))
}

func TestStructTypedExtend(t *testing.T) {
	s := z.Struct(accountShape{ID: z.Int().GT(10)})
	extended := s.Extend(accountShape{ID: z.Int().GT(0)})
	var dest account
	require.Empty(t, extended.Parse(map[string]any{"id": 2}, &dest))
	require.NotEmpty(t, s.Parse(map[string]any{"id": 2}, &dest))
}

func TestStructTypedMerge(t *testing.T) {
	s := z.Struct(accountShape{ID: z.Int().GT(10)}).Merge(z.Struct(accountShape{ID: z.Int().GT(5)}), z.Struct(accountShape{ID: z.Int().GT(0)}).Strict())
	var dest account
	require.Empty(t, s.Parse(map[string]any{"id": 2}, &dest))
	require.NotEmpty(t, s.Parse(map[string]any{"id": 2, "home": nil}, &dest))
}

func TestStructTypedTransform(t *testing.T) {
	s := z.Struct(accountShape{ID: z.Int()}).Transform(func(v *account, ctx z.Ctx) error { v.ID++; return nil })
	var dest account
	require.Empty(t, s.Parse(map[string]any{"id": "4"}, &dest))
	require.Equal(t, 5, dest.ID)
}

func TestStructTypedTest(t *testing.T) {
	s := z.Struct(accountShape{ID: z.Int()}).Test(z.TestFunc("id", func(v *account, ctx z.Ctx) bool { return v.ID == 3 }))
	require.NotEmpty(t, s.Parse(map[string]any{"id": 2}, &account{}))
}

func TestStructTypedTestFunc(t *testing.T) {
	s := z.Struct(accountShape{}).TestFunc(func(v *account, ctx z.Ctx) bool { return false })
	require.NotEmpty(t, s.Parse(map[string]any{}, &account{}))
}

func TestStructTypedZSS(t *testing.T) {
	doc := z.ToZSS(typedAccount().Pick("ID"))
	require.Equal(t, "account", doc.Root.GoTypes[0].Name)
	require.Len(t, doc.Root.Fields, 1)
	require.NotNil(t, doc.Root.Fields["ID"])
	require.Equal(t, `zog:"id"`, doc.Root.FieldMeta["ID"].Tags)
	require.NotNil(t, doc.Root.Strict)
}

func TestStructTypedZSSWithoutModel(t *testing.T) {
	doc := z.EXPERIMENTAL_TO_ZSS[any](typedAccount())
	require.Empty(t, doc.Root.FieldMeta)
	home := doc.Root.Fields["Home"]
	require.Empty(t, home.GoTypes)
	require.Empty(t, home.FieldMeta)
	require.Empty(t, home.Fields["City"].GoTypes)
}

func TestStructTypedZSSWrappedFields(t *testing.T) {
	a := z.Struct(addressShape{City: z.String()})
	identity := func(v address, _ z.Ctx) (address, error) { return v, nil }
	for name, field := range map[string]z.SchemaFor[address]{
		"preprocess": z.Preprocess(func(city string, _ z.Ctx) (address, error) { return address{city}, nil }, a),
		"boxed":      z.Boxed(a, identity, identity),
	} {
		t.Run(name, func(t *testing.T) {
			s := z.Struct(accountShape{Home: field})
			hidden := z.EXPERIMENTAL_TO_ZSS[any](s).Root.Fields["Home"].Element
			require.Empty(t, hidden.GoTypes)
			require.Empty(t, hidden.FieldMeta)
			require.Empty(t, hidden.Fields["City"].GoTypes)

			model := z.EXPERIMENTAL_TO_ZSS[account](s).Root.Fields["Home"].Element
			require.Equal(t, "address", model.GoTypes[0].Name)
			require.Equal(t, `zog:"city" json:"town"`, model.FieldMeta["City"].Tags)
			require.Equal(t, "string", model.Fields["City"].GoTypes[0].Name)
		})
	}
}

type treeNode struct {
	Name string
	Next *treeNode
}

type treeNodeShape struct {
	z.ZShapeFor[treeNode]
	Name z.SchemaFor[string]
	Next z.SchemaFor[*treeNode]
}

func treeSchema() *z.StructSchema[treeNode] {
	return z.EXPERIMENTAL_RECURSIVE(func(self z.StructSelf[treeNode]) *z.StructSchema[treeNode] {
		return z.Struct(treeNodeShape{Name: z.String().Required(), Next: z.Ptr(self())})
	})
}

func TestStructTypedRecursive(t *testing.T) {
	var dest treeNode
	input := map[string]any{"Name": "a", "Next": map[string]any{"Name": "b"}}
	require.Empty(t, treeSchema().Parse(input, &dest))
	require.Equal(t, treeNode{Name: "a", Next: &treeNode{Name: "b"}}, dest)
}

func TestStructTypedRecursiveUpdater(t *testing.T) {
	s := z.EXPERIMENTAL_RECURSIVE(func(self z.StructSelf[treeNode]) *z.StructSchema[treeNode] {
		child := self(func(s *z.StructSchema[treeNode]) *z.StructSchema[treeNode] {
			c := *s
			return c.Strict()
		})
		return z.Struct(treeNodeShape{Next: z.Ptr(child)})
	})
	require.NotEmpty(t, s.Parse(map[string]any{"Next": map[string]any{"extra": true}}, &treeNode{}))
	require.Empty(t, s.Parse(map[string]any{"extra": true}, &treeNode{}))
}

func treeUnion() *z.UnionSchema[treeNode] {
	return z.EXPERIMENTAL_RECURSIVE(func(self z.UnionSelf[treeNode]) *z.UnionSchema[treeNode] {
		return z.EXPERIMENTAL_UNION(z.Group(
			z.Struct(treeNodeShape{Name: z.String().Required()}).Strict(),
			z.Struct(treeNodeShape{Next: z.Ptr(self()).NotNil()}).Strict(),
		))
	})
}

func TestExperimentalRecursiveUnion(t *testing.T) {
	var dest treeNode
	s := treeUnion()
	require.Empty(t, s.Parse(map[string]any{"Next": map[string]any{"Name": "leaf"}}, &dest))
	require.Equal(t, treeNode{Next: &treeNode{Name: "leaf"}}, dest)
	doc := z.ToZSS(s)
	require.Empty(t, doc.Defs)
	require.Equal(t, "#/root", *doc.Root.Children[1].Fields["Next"].Element.Ref)
}

func treePointer() *z.PointerSchema[treeNode] {
	type pointer = z.PointerSchema[treeNode]
	return z.EXPERIMENTAL_RECURSIVE(func(self z.Self[*treeNode, *pointer]) *pointer {
		return z.Ptr(z.Struct(treeNodeShape{Name: z.String().Min(2), Next: self()}))
	})
}

func TestRecursivePointerSelf(t *testing.T) {
	var dest *treeNode
	require.Empty(t, treePointer().Parse(map[string]any{"Next": map[string]any{"Name": "leaf"}}, &dest))
	require.Equal(t, &treeNode{Name: "leaf"}, dest.Next)
}

func TestStructTypedCallbackZSS(t *testing.T) {
	s := z.Struct(accountShape{}).Test(z.TestFunc("id", func(a *account, _ z.Ctx) bool { return a.ID > 0 },
		z.IssuePath([]string{"id"}), z.Message("invalid ID")))
	doc := z.EXPERIMENTAL_TO_ZSS[account](s)
	require.Len(t, doc.Root.Processors, 1)
	test := doc.Root.Processors[0].Test
	require.NotNil(t, test)
	require.Equal(t, "id", string(test.ID))
	require.Equal(t, "invalid ID", test.Message)
	require.Equal(t, []string{"id"}, test.IssuePath)
}

func TestTypedCallbackNamedMap(t *testing.T) {
	type scores map[string]int
	var dest struct{ Scores scores }
	s := z.Struct(z.Shape{"Scores": z.EXPERIMENTAL_MAP(z.String(), z.Int()).Transform(func(v *map[string]int, _ z.Ctx) error {
		*v = map[string]int{"total": (*v)["points"] + 1}
		return nil
	})})
	require.Empty(t, s.Parse(map[string]any{"Scores": map[string]int{"points": 2}}, &dest))
	require.Equal(t, scores{"total": 3}, dest.Scores)
}

type wrappedString struct{ z.SchemaFor[string] }

func TestStructTypedValueSchemaWrapper(t *testing.T) {
	s := z.Struct(addressShape{City: wrappedString{z.String().Required()}})
	var dest address
	require.Empty(t, s.Parse(map[string]any{"city": "Lima"}, &dest))
	require.Equal(t, "Lima", dest.City)
	require.NotEmpty(t, s.Parse(map[string]any{}, &address{}))
}

func TestStructTypedPanicsOnInvalidShape(t *testing.T) {
	type unknownFieldShape struct {
		z.ZShapeFor[address]
		Town z.SchemaFor[string]
	}
	type notStructShape struct{ z.ZShapeFor[string] }
	var nilSchema *z.StringSchema[string]
	for name, tc := range map[string]struct {
		build func()
		want  string
	}{
		"non-struct model": {func() { z.Struct(notStructShape{}) }, "Invalid Struct Shape"},
		"nil schema":       {func() { z.Struct(addressShape{City: nilSchema}) }, "Invalid Shape Field"},
		"unknown field":    {func() { z.Struct(unknownFieldShape{Town: z.String()}) }, "Invalid Shape Field"},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() { require.Contains(t, recover(), tc.want) }()
			tc.build()
		})
	}
}

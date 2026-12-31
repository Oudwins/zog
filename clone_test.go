package zog

import (
	"testing"
	"time"

	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/require"
)

type cloneUser struct{ Name string }

type cloneUserShape struct {
	ZShapeFor[cloneUser]
	Name SchemaFor[string]
}

// Appends a test that always returns ok
func addStringRule(s *StringSchema[string], ok bool) {
	s.TestFunc(func(*string, Ctx) bool { return ok })
}

func addNumberRule(s *NumberSchema[int], ok bool) {
	s.TestFunc(func(*int, Ctx) bool { return ok })
}

func addBoolRule(s *BoolSchema[bool], ok bool) {
	s.TestFunc(func(*bool, Ctx) bool { return ok })
}

func addTimeRule(s *TimeSchema, ok bool) {
	s.TestFunc(func(*time.Time, Ctx) bool { return ok })
}

func addAnyRule(s *AnySchema, ok bool) {
	s.TestFunc(func(*any, Ctx) bool { return ok })
}

func addSliceRule(s *SliceSchema[string], ok bool) {
	s.TestFunc(func(*[]string, Ctx) bool { return ok })
}

func addMapRule(s *MapSchema[string, int], ok bool) {
	s.TestFunc(func(*map[string]int, Ctx) bool { return ok })
}

func addDynamicStructRule(s *DynamicStructSchema, ok bool) {
	s.TestFunc(func(any, Ctx) bool { return ok })
}

func addStructRule(s *StructSchema[cloneUser], ok bool) {
	s.TestFunc(func(*cloneUser, Ctx) bool { return ok })
}

// Checks that rules added to a schema or one of its clones do not reach the others
func testCloneRules[S ZogSchema](t *testing.T, base S, clone func(S) S, addRule func(s S, ok bool), run func(S) ZogIssueList) {
	t.Helper()
	// Three appends leave spare capacity, so a clone sharing the backing array would have its next rule overwritten
	for range 3 {
		addRule(base, true)
	}
	failing, untouched := clone(base), clone(base)

	addRule(failing, false)
	addRule(base, true)
	require.Len(t, run(failing), 1)
	require.Empty(t, run(base))
	require.Empty(t, run(untouched))

	addRule(base, false)
	require.Len(t, run(base), 1)
	require.Empty(t, run(untouched))
	require.Len(t, run(clone(base)), 1, "a clone keeps the rules of its original")
}

func TestStringClone(t *testing.T) {
	testCloneRules(t, String(), (*StringSchema[string]).Clone, addStringRule, func(s *StringSchema[string]) ZogIssueList {
		var dest string
		return s.Parse("a", &dest)
	})
}

func TestNumberClone(t *testing.T) {
	testCloneRules(t, Int(), (*NumberSchema[int]).Clone, addNumberRule, func(s *NumberSchema[int]) ZogIssueList {
		var dest int
		return s.Parse(1, &dest)
	})
}

func TestBoolClone(t *testing.T) {
	testCloneRules(t, Bool(), (*BoolSchema[bool]).Clone, addBoolRule, func(s *BoolSchema[bool]) ZogIssueList {
		var dest bool
		return s.Parse(true, &dest)
	})
}

func TestTimeClone(t *testing.T) {
	testCloneRules(t, Time(), (*TimeSchema).Clone, addTimeRule, func(s *TimeSchema) ZogIssueList {
		var dest time.Time
		return s.Parse("2020-01-01T00:00:00Z", &dest)
	})
}

func TestTimeCloneKeepsFormat(t *testing.T) {
	var dest time.Time
	require.Empty(t, Time(Time.Format(time.DateOnly)).Clone().Parse("2020-01-02", &dest))
	require.Equal(t, time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC), dest)
}

func TestAnyClone(t *testing.T) {
	testCloneRules(t, EXPERIMENTAL_ANY(), (*AnySchema).Clone, addAnyRule, func(s *AnySchema) ZogIssueList {
		var dest any
		return s.Parse("a", &dest)
	})
}

func TestSliceClone(t *testing.T) {
	testCloneRules(t, Slice(String()), (*SliceSchema[string]).Clone, addSliceRule, func(s *SliceSchema[string]) ZogIssueList {
		var dest []string
		return s.Parse([]string{"a"}, &dest)
	})
}

func TestMapClone(t *testing.T) {
	testCloneRules(t, EXPERIMENTAL_MAP(String(), Int()), (*MapSchema[string, int]).Clone, addMapRule, func(s *MapSchema[string, int]) ZogIssueList {
		var dest map[string]int
		return s.Parse(map[string]int{"a": 1}, &dest)
	})
}

func TestDynamicStructClone(t *testing.T) {
	testCloneRules(t, Struct(Shape{"Name": String()}), (*DynamicStructSchema).Clone, addDynamicStructRule, func(s *DynamicStructSchema) ZogIssueList {
		var dest cloneUser
		return s.Parse(map[string]any{"Name": "a"}, &dest)
	})
}

func TestStructClone(t *testing.T) {
	testCloneRules(t, Struct(cloneUserShape{Name: String()}), (*StructSchema[cloneUser]).Clone, addStructRule, func(s *StructSchema[cloneUser]) ZogIssueList {
		var dest cloneUser
		return s.Parse(map[string]any{"Name": "a"}, &dest)
	})
}

func TestStructCloneStrict(t *testing.T) {
	base := Struct(cloneUserShape{Name: String()})
	strict := base.Clone().Strict()
	data := map[string]any{"Name": "a", "extra": 1}
	var dest cloneUser
	require.Empty(t, base.Parse(data, &dest))
	require.Len(t, strict.Parse(data, &dest), 1)
	require.Len(t, strict.Clone().Parse(data, &dest), 1)
}

func TestPtrClone(t *testing.T) {
	base := Ptr(String())
	required := base.Clone().NotNil()
	var dest *string
	require.Empty(t, base.Parse(nil, &dest))
	require.Len(t, required.Parse(nil, &dest), 1)
	require.Len(t, required.Clone().Parse(nil, &dest), 1)
}

func TestPreprocessClone(t *testing.T) {
	schema := Preprocess(func(s string, _ Ctx) (string, error) { return s + "!", nil }, String().Min(3)).Clone()
	var dest string
	require.Empty(t, schema.Parse("ab", &dest))
	require.Equal(t, "ab!", dest)
	require.Len(t, schema.Parse("a", &dest), 1)
}

func cloneBoxed() *BoxedSchema[cloneUser, string] {
	return Boxed(String().Min(3),
		func(u cloneUser, _ Ctx) (string, error) { return u.Name, nil },
		func(name string, _ Ctx) (cloneUser, error) { return cloneUser{name}, nil },
	)
}

func TestBoxedClone(t *testing.T) {
	schema := cloneBoxed().Clone()
	var dest cloneUser
	require.Empty(t, schema.Parse("abc", &dest))
	require.Equal(t, cloneUser{"abc"}, dest)
	require.Len(t, schema.Parse("a", &dest), 1)
}

func TestCustomFuncClone(t *testing.T) {
	schema := CustomFunc(func(s *string, _ Ctx) bool { return *s == "a" }).Clone()
	var dest string
	require.Empty(t, schema.Parse("a", &dest))
	require.Len(t, schema.Parse("b", &dest), 1)
}

func cloneCustomSchema() *CustomSchema {
	return Use(&testExperimentalSchema{
		dtype: zconst.TypeString,
		validator: func(val any) bool {
			if ptr, ok := val.(*string); ok {
				return *ptr == "a"
			}
			return val == "a"
		},
		errorMsg: "must be a",
	})
}

func TestUseClone(t *testing.T) {
	schema := Struct(Shape{"Name": cloneCustomSchema().Clone()})
	var dest cloneUser
	require.Empty(t, schema.Parse(map[string]any{"Name": "a"}, &dest))
	require.Len(t, schema.Parse(map[string]any{"Name": "b"}, &dest), 1)
}

func TestUnionClone(t *testing.T) {
	schema := EXPERIMENTAL_UNION(Group(Int().LT(0), Int().GT(10))).Clone()
	var dest int
	require.Empty(t, schema.Parse(11, &dest))
	require.Len(t, schema.Parse(5, &dest), 2)
}

func TestDynamicUnionClone(t *testing.T) {
	branches := []ZogSchema{Int().LT(0), Int().GT(10)}
	schema := EXPERIMENTAL_UNION_DYNAMIC(branches).Clone()
	branches[0] = Int()
	var dest int
	require.Empty(t, schema.Parse(11, &dest))
	require.Len(t, schema.Parse(5, &dest), 2)
}

type cloneNode struct {
	Value int
	Next  *cloneNode
}

type cloneNodeShape struct {
	ZShapeFor[cloneNode]
	Value SchemaFor[int]
	Next  SchemaFor[*cloneNode]
}

func TestLazySchemaClone(t *testing.T) {
	var ref *LazySchema[cloneNode]
	runs := 0
	EXPERIMENTAL_RECURSIVE(func(self StructSelf[cloneNode]) *StructSchema[cloneNode] {
		// Cloning the reference must not resolve it, the recursive schema does not exist yet
		ref = self(func(s *StructSchema[cloneNode]) *StructSchema[cloneNode] {
			runs++
			return s.Clone().Strict()
		}).Clone()
		return Struct(cloneNodeShape{Value: Int(), Next: Ptr(ref)})
	})
	var dest cloneNode
	require.Len(t, ref.Clone().Parse(map[string]any{"Value": 1, "extra": 1}, &dest), 1)
	require.Len(t, ref.Parse(map[string]any{"Value": 1, "extra": 1}, &dest), 1)
	require.Equal(t, 1, runs, "clones share the resolved schema")
}

func TestDynamicLazySchemaClone(t *testing.T) {
	runs := 0
	schema := EXPERIMENTAL_RECURSIVE(func(self RecursiveSchema[*DynamicStructSchema]) *DynamicStructSchema {
		child := self(func(s *DynamicStructSchema) *DynamicStructSchema {
			runs++
			return s.Clone().Strict()
		})
		clone := child.Clone()
		require.True(t, clone.edited)
		return Struct(Shape{"Value": Int(), "Next": Ptr(Bind[cloneNode](clone))})
	})
	data := map[string]any{"Value": 1, "extra": 1, "Next": map[string]any{"Value": 2, "extra": 1}}
	var dest cloneNode
	issues := schema.Parse(data, &dest)
	require.Len(t, issues, 1, "only the child is strict")
	require.Equal(t, []string{"Next"}, issues[0].Path)
	require.Len(t, schema.Parse(data, &dest), 1)
	require.Equal(t, 1, runs)
}

func TestCloneCopiesModifiers(t *testing.T) {
	base := String()
	clone := base.Clone().Required()
	var dest string
	require.Empty(t, base.Parse(nil, &dest))
	require.Len(t, clone.Parse(nil, &dest), 1)
	require.Len(t, clone.Clone().Parse(nil, &dest), 1)

	require.Empty(t, String().Default("a").Clone().Parse(nil, &dest))
	require.Equal(t, "a", dest)
	require.Empty(t, String().Min(3).Catch("caught").Clone().Parse("a", &dest))
	require.Equal(t, "caught", dest)
	coercer := WithCoercer(func(any) (any, error) { return "coerced", nil })
	require.Empty(t, String(coercer).Clone().Parse(1, &dest))
	require.Equal(t, "coerced", dest)
}

func TestCloneIgnoresLaterChangesToOriginal(t *testing.T) {
	email := String().Trim().Min(1).Email()
	work := email.Clone().HasSuffix("@company.com")
	email.HasPrefix("admin").Required().Describe("later")

	var dest string
	require.Empty(t, work.Parse(" jane@company.com ", &dest))
	require.Equal(t, "jane@company.com", dest)
	require.Empty(t, work.Parse(nil, &dest))
	require.Nil(t, work.GetMeta())

	issues := work.Parse("jane@other.com", &dest)
	require.Len(t, issues, 1)
	require.Equal(t, zconst.IssueCodeHasSuffix, issues[0].Code)
	issues = email.Parse("jane@other.com", &dest)
	require.Len(t, issues, 1)
	require.Equal(t, zconst.IssueCodeHasPrefix, issues[0].Code)

	email.Default("default").Catch("caught")
	dest = ""
	require.Empty(t, work.Parse(nil, &dest))
	require.Empty(t, dest)
	require.Len(t, work.Parse("jane@other.com", &dest), 1)
}

func TestCloneSharesChildren(t *testing.T) {
	name := String()
	base := Struct(Shape{"Name": name})
	clone := base.Clone()
	name.Min(3)
	var dest cloneUser
	require.Len(t, base.Parse(map[string]any{"Name": "a"}, &dest), 1)
	require.Len(t, clone.Parse(map[string]any{"Name": "a"}, &dest), 1)
}

func TestDynamicStructCloneCopiesShape(t *testing.T) {
	shape := Shape{"Name": String()}
	base := Struct(shape)
	clone := base.Clone()
	shape["Name"] = String().Min(3)
	var dest cloneUser
	require.Len(t, base.Parse(map[string]any{"Name": "a"}, &dest), 1)
	require.Empty(t, clone.Parse(map[string]any{"Name": "a"}, &dest))
}

// Go 1.24 cannot make weak pointers to static values, which metadata needs
var staticClone = staticPtr.Clone()

func TestPackageLevelCloneMetadata(t *testing.T) {
	registry := NewMetaRegistry()
	registry.Add(staticClone, SchemaMetadata{"a": 1})
	require.Equal(t, SchemaMetadata{"a": 1}, registry.Get(staticClone))
}

func testCloneMetadata[S schemaWithMetadata[S]](t *testing.T, base S, clone func(S) S) {
	t.Helper()
	require.Nil(t, clone(base).GetMeta())

	id := t.Name()
	custom := NewMetaRegistry()
	base.Meta(zconst.MetaKeyID, id).Describe("base").Registry(custom, "a", 1)
	defer GlobalMetaRegistry.Remove(base)

	c := clone(base)
	require.Equal(t, SchemaMetadata{zconst.MetaKeyDescription: "base"}, c.GetMeta())
	require.False(t, custom.Has(c))

	c.Describe("clone")
	require.Equal(t, SchemaMetadata{zconst.MetaKeyID: id, zconst.MetaKeyDescription: "base"}, base.GetMeta())
	require.Equal(t, SchemaMetadata{zconst.MetaKeyDescription: "clone"}, c.GetMeta())
}

func TestCloneMetadata(t *testing.T) {
	t.Run("StringSchema", func(t *testing.T) { testCloneMetadata(t, String(), (*StringSchema[string]).Clone) })
	t.Run("NumberSchema", func(t *testing.T) { testCloneMetadata(t, Int(), (*NumberSchema[int]).Clone) })
	t.Run("BoolSchema", func(t *testing.T) { testCloneMetadata(t, Bool(), (*BoolSchema[bool]).Clone) })
	t.Run("TimeSchema", func(t *testing.T) { testCloneMetadata(t, Time(), (*TimeSchema).Clone) })
	t.Run("AnySchema", func(t *testing.T) { testCloneMetadata(t, EXPERIMENTAL_ANY(), (*AnySchema).Clone) })
	t.Run("SliceSchema", func(t *testing.T) { testCloneMetadata(t, Slice(String()), (*SliceSchema[string]).Clone) })
	t.Run("MapSchema", func(t *testing.T) {
		testCloneMetadata(t, EXPERIMENTAL_MAP(String(), Int()), (*MapSchema[string, int]).Clone)
	})
	t.Run("DynamicStructSchema", func(t *testing.T) { testCloneMetadata(t, Struct(Shape{}), (*DynamicStructSchema).Clone) })
	t.Run("StructSchema", func(t *testing.T) {
		testCloneMetadata(t, Struct(cloneUserShape{}), (*StructSchema[cloneUser]).Clone)
	})
	t.Run("PointerSchema", func(t *testing.T) { testCloneMetadata(t, Ptr(String()), (*PointerSchema[string]).Clone) })
	t.Run("PreprocessSchema", func(t *testing.T) {
		testCloneMetadata(t, Preprocess(staticConvert, String()), (*PreprocessSchema[string, string]).Clone)
	})
	t.Run("BoxedSchema", func(t *testing.T) { testCloneMetadata(t, cloneBoxed(), (*BoxedSchema[cloneUser, string]).Clone) })
	t.Run("Custom", func(t *testing.T) {
		testCloneMetadata(t, CustomFunc(func(*string, Ctx) bool { return true }), (*Custom[string]).Clone)
	})
	t.Run("CustomSchema", func(t *testing.T) { testCloneMetadata(t, cloneCustomSchema(), (*CustomSchema).Clone) })
	t.Run("DynamicUnionSchema", func(t *testing.T) {
		testCloneMetadata(t, EXPERIMENTAL_UNION_DYNAMIC([]ZogSchema{String()}), (*DynamicUnionSchema).Clone)
	})
	t.Run("UnionSchema", func(t *testing.T) {
		testCloneMetadata(t, EXPERIMENTAL_UNION(Group(String())), (*UnionSchema[string]).Clone)
	})
	t.Run("lazySchema", func(t *testing.T) {
		testCloneMetadata(t, lazy(func() ZogSchema { return String() }), (*lazySchema).Clone)
	})
	t.Run("LazySchema", func(t *testing.T) {
		testCloneMetadata(t, &LazySchema[string]{lazy(func() ZogSchema { return String() })}, (*LazySchema[string]).Clone)
	})
}

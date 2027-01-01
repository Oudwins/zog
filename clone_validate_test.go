package zog

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestValidateStringClone(t *testing.T) {
	testCloneRules(t, String(), (*StringSchema[string]).Clone, addStringRule, func(s *StringSchema[string]) ZogIssueList {
		val := "a"
		return s.Validate(&val)
	})
}

func TestValidateNumberClone(t *testing.T) {
	testCloneRules(t, Int(), (*NumberSchema[int]).Clone, addNumberRule, func(s *NumberSchema[int]) ZogIssueList {
		val := 1
		return s.Validate(&val)
	})
}

func TestValidateBoolClone(t *testing.T) {
	testCloneRules(t, Bool(), (*BoolSchema[bool]).Clone, addBoolRule, func(s *BoolSchema[bool]) ZogIssueList {
		val := true
		return s.Validate(&val)
	})
}

func TestValidateTimeClone(t *testing.T) {
	testCloneRules(t, Time(), (*TimeSchema).Clone, addTimeRule, func(s *TimeSchema) ZogIssueList {
		val := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		return s.Validate(&val)
	})
}

func TestValidateAnyClone(t *testing.T) {
	testCloneRules(t, EXPERIMENTAL_ANY(), (*AnySchema).Clone, addAnyRule, func(s *AnySchema) ZogIssueList {
		var val any = "a"
		return s.Validate(&val)
	})
}

func TestValidateSliceClone(t *testing.T) {
	testCloneRules(t, Slice(String()), (*SliceSchema[string]).Clone, addSliceRule, func(s *SliceSchema[string]) ZogIssueList {
		return s.Validate(&[]string{"a"})
	})
}

func TestValidateMapClone(t *testing.T) {
	testCloneRules(t, EXPERIMENTAL_MAP(String(), Int()), (*MapSchema[string, int]).Clone, addMapRule, func(s *MapSchema[string, int]) ZogIssueList {
		return s.Validate(&map[string]int{"a": 1})
	})
}

func TestValidateDynamicStructClone(t *testing.T) {
	testCloneRules(t, Struct(Shape{"Name": String()}), (*DynamicStructSchema).Clone, addDynamicStructRule, func(s *DynamicStructSchema) ZogIssueList {
		return s.Validate(&cloneUser{"a"})
	})
}

func TestValidateStructClone(t *testing.T) {
	testCloneRules(t, Struct(cloneUserShape{Name: String()}), (*StructSchema[cloneUser]).Clone, addStructRule, func(s *StructSchema[cloneUser]) ZogIssueList {
		return s.Validate(&cloneUser{"a"})
	})
}

func TestValidatePtrClone(t *testing.T) {
	base := Ptr(String())
	required := base.Clone().NotNil()
	var val *string
	require.Empty(t, base.Validate(&val))
	require.Len(t, required.Validate(&val), 1)
	require.Len(t, required.Clone().Validate(&val), 1)
}

func TestValidatePreprocessClone(t *testing.T) {
	schema := Preprocess(func(s *string, _ Ctx) (string, error) { return *s + "!", nil }, String().Min(3)).Clone()
	val := "ab"
	require.Empty(t, schema.Validate(&val))
	require.Equal(t, "ab!", val)
	val = "a"
	require.Len(t, schema.Validate(&val), 1)
}

func TestValidateBoxedClone(t *testing.T) {
	schema := cloneBoxed().Clone()
	require.Empty(t, schema.Validate(&cloneUser{"abc"}))
	require.Len(t, schema.Validate(&cloneUser{"a"}), 1)
}

func TestValidateCustomFuncClone(t *testing.T) {
	schema := CustomFunc(func(s *string, _ Ctx) bool { return *s == "a" }).Clone()
	a, b := "a", "b"
	require.Empty(t, schema.Validate(&a))
	require.Len(t, schema.Validate(&b), 1)
}

func TestValidateUseClone(t *testing.T) {
	schema := Struct(Shape{"Name": cloneCustomSchema().Clone()})
	require.Empty(t, schema.Validate(&cloneUser{"a"}))
	require.Len(t, schema.Validate(&cloneUser{"b"}), 1)
}

func TestValidateUnionClone(t *testing.T) {
	schema := EXPERIMENTAL_UNION(Group(Int().LT(0), Int().GT(10))).Clone()
	valid, invalid := 11, 5
	require.Empty(t, schema.Validate(&valid))
	require.Len(t, schema.Validate(&invalid), 2)
}

func TestValidateDynamicUnionClone(t *testing.T) {
	schema := EXPERIMENTAL_UNION_DYNAMIC([]ZogSchema{Int().LT(0), Int().GT(10)}).Clone()
	valid, invalid := 11, 5
	require.Empty(t, schema.Validate(&valid))
	require.Len(t, schema.Validate(&invalid), 2)
}

func TestValidateLazySchemaClone(t *testing.T) {
	var ref *LazySchema[cloneNode]
	EXPERIMENTAL_RECURSIVE(func(self StructSelf[cloneNode]) *StructSchema[cloneNode] {
		ref = self()
		return Struct(cloneNodeShape{Value: Int().GT(0), Next: Ptr(ref.Clone())})
	})
	require.Empty(t, ref.Clone().Validate(&cloneNode{Value: 1, Next: &cloneNode{Value: 1}}))
	require.Len(t, ref.Clone().Validate(&cloneNode{Value: -1, Next: &cloneNode{Value: -1}}), 2)
}

func TestValidateDynamicLazySchemaClone(t *testing.T) {
	schema := EXPERIMENTAL_RECURSIVE(func(self RecursiveSchema[*DynamicStructSchema]) *DynamicStructSchema {
		return Struct(Shape{"Value": Int().GT(0), "Next": Ptr(Bind[cloneNode](self().Clone()))})
	})
	require.Empty(t, schema.Validate(&cloneNode{Value: 1, Next: &cloneNode{Value: 1}}))
	require.Len(t, schema.Validate(&cloneNode{Value: -1, Next: &cloneNode{Value: -1}}), 2)
}

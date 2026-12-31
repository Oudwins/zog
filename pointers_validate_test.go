package zog

import (
	"testing"

	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/pkgs/internals/tutils"
	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

func TestValidatePtrPrimitive(t *testing.T) {
	var out *int = new(int)
	*out = 10
	s := Ptr(Int())
	errs := s.Validate(&out)
	assert.Empty(t, errs)

	out = nil
	errs = s.Validate(&out)
	assert.Empty(t, errs)

	errs = s.Validate(nil)
	assert.NotNil(t, errs)
	assert.Equal(t, zconst.IssueCodeInvalidType, errs[0].Code)
}

func TestPtrValidateFormatter(t *testing.T) {
	var dest *int
	fmt := WithIssueFormatter(func(e *ZogIssue, ctx Ctx) {
		e.SetMessage("test2")
	})
	validator := Ptr(Int().GTE(10)).NotNil(Message("test1"))
	errs := validator.Validate(&dest, fmt)
	assert.Equal(t, "test1", errs[0].Message)
	validator2 := Ptr(Int()).NotNil()
	errs2 := validator2.Validate(&dest, fmt)
	assert.Equal(t, "test2", errs2[0].Message)
}

func TestValidatePtrInStruct(t *testing.T) {
	type TestStruct struct {
		Value *int
	}

	val := 10
	out := TestStruct{Value: &val}
	s := Struct(Shape{
		"value": Ptr(Int()),
	})
	errs := s.Validate(&out)
	assert.Empty(t, errs)
	assert.Equal(t, 10, *out.Value)
}

func TestValidatePtrInAnyField(t *testing.T) {
	s := Struct(Shape{"Value": Ptr(Int().GT(0))})
	n := 1
	dest := struct{ Value any }{Value: &n}
	assert.Empty(t, s.Validate(&dest))

	n = -1
	assert.Contains(t, Issues.Flatten(s.Validate(&dest)), "Value")
}

func TestValidatePtrPtrInStruct(t *testing.T) {
	type TestStruct struct {
		Value **int
	}

	val := 10
	pval := &val
	out := TestStruct{Value: &pval}
	s := Struct(Shape{
		"value": Ptr(Ptr(Int())),
	})

	errs := s.Validate(&out)
	assert.Empty(t, errs)
	assert.Equal(t, 10, **out.Value)

	out.Value = nil
	errs = s.Validate(&out)
	assert.Empty(t, errs)
}

func TestValidatePtrNestedStructs(t *testing.T) {
	type Inner struct {
		Value *int
	}
	type Outer struct {
		Inner *Inner
	}

	val := 10
	inner := Inner{Value: &val}
	out := Outer{Inner: &inner}

	schema := Struct(Shape{
		"inner": Ptr(Struct(Shape{
			"value": Ptr(Int()),
		})),
	})

	errs := schema.Validate(&out)
	assert.Empty(t, errs)
	assert.Equal(t, 10, *out.Inner.Value)
}

func TestValidatePtrInSlice(t *testing.T) {
	schema := Slice(Ptr(Int()).NotNil())
	v1, v2, v3 := 10, 20, 30
	var v4 *int
	out := []*int{&v1, &v2, &v3, v4}

	errs := schema.Validate(&out)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)
	assert.Equal(t, 10, *out[0])
	assert.Equal(t, 20, *out[1])
	assert.Equal(t, 30, *out[2])
}

func TestValidatePtrSliceStruct(t *testing.T) {
	type TestStruct struct {
		Value int
	}

	schema := Slice(Ptr(Bind[TestStruct](Struct(Shape{
		"value": Int(),
	}))))
	out := []*TestStruct{
		{Value: 10},
		{Value: 20},
		{Value: 30},
	}

	errs := schema.Validate(&out)
	assert.Empty(t, errs)
	assert.Equal(t, 10, out[0].Value)
	assert.Equal(t, 20, out[1].Value)
	assert.Equal(t, 30, out[2].Value)
}

func TestValidatePtrRequired(t *testing.T) {
	schema := Ptr(String())
	var dest *string
	errs := schema.Validate(&dest)
	assert.Empty(t, errs)

	schema = Ptr(String()).NotNil()
	errs = schema.Validate(&dest)
	assert.NotEmpty(t, errs)
	tutils.VerifyDefaultIssueMessages(t, errs)

	str := "test"
	dest = &str
	errs = schema.Validate(&dest)
	assert.Empty(t, errs)
}

func TestValidatePtrToStruct(t *testing.T) {
	type TestStruct struct {
		Value *int
	}

	val := 10
	dest := &TestStruct{Value: &val}
	s := Ptr(Bind[TestStruct](Struct(Shape{
		"value": Ptr(Int()),
	})))

	errs := s.Validate(&dest)
	assert.Empty(t, errs)
	assert.Equal(t, 10, *dest.Value)
}

func TestValidatePtrToSlice(t *testing.T) {
	v1, v2, v3 := 10, 20, 30
	dest := &[]*int{&v1, &v2, &v3}
	s := Ptr(Slice(Ptr(Int())))

	errs := s.Validate(&dest)
	assert.Empty(t, errs)
	assert.Equal(t, 10, *(*dest)[0])
	assert.Equal(t, 20, *(*dest)[1])
	assert.Equal(t, 30, *(*dest)[2])
}

func TestValidatePtrReusesContexts(t *testing.T) {
	val := 10
	p1 := &val
	p2 := &p1
	p3 := &p2
	var null *int
	single := Ptr(Int())
	nested := Ptr(Ptr(Ptr(Int())))

	tests := map[string]struct {
		contexts int // contexts each call takes from the pool
		validate func() ZogIssueList
	}{
		"nil pointer":     {1, func() ZogIssueList { return single.Validate(&null) }},
		"nested pointers": {4, func() ZogIssueList { return nested.Validate(&p3) }},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			created := 0
			newCtx := p.SchemaCtxPool.New
			p.SchemaCtxPool.New = func() any {
				created++
				return newCtx()
			}
			defer func() { p.SchemaCtxPool.New = newCtx }()

			const runs = 1000
			for range runs {
				assert.Empty(t, tt.validate())
			}
			// Not zero because the race detector makes pools drop a quarter of the objects at random
			assert.Less(t, created, runs*tt.contexts/2)
		})
	}
}

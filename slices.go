package zog

import (
	"fmt"
	"reflect"

	"github.com/Oudwins/zog/conf"
	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/pkgs/internals/weakmap"
	"github.com/Oudwins/zog/zconst"
)

// ! INTERNALS
var _ SchemaFor[[]any] = &SliceSchema[any]{}

type SliceSchema[T any] struct {
	processors  []p.ZProcessor[any]
	schema      SchemaFor[T]
	required    *p.Test[any]
	defaultFunc func() []T
	// catch          any
	coercer conf.CoercerFunc
	isNot   bool
}

type NotSliceSchema[T any] interface {
	Len(n int, options ...TestOption) *SliceSchema[T]
	Contains(value T, options ...TestOption) *SliceSchema[T]
}

// Returns the type of the schema
func (v *SliceSchema[T]) getType() zconst.ZogType {
	return zconst.TypeSlice
}

// Sets the coercer for the schema
func (v *SliceSchema[T]) setCoercer(c conf.CoercerFunc) {
	v.coercer = c
}

func (v *SliceSchema[T]) metaRef() weakmap.Ref {
	return weakmap.NewRef(v)
}

// ! USER FACING FUNCTIONS

// Creates a slice schema. That is a Zog representation of a slice.
// It takes a SchemaFor[T] which will be used to validate against all the items in the slice.
func Slice[T any](schema SchemaFor[T], opts ...SchemaOption) *SliceSchema[T] {
	s := &SliceSchema[T]{
		schema:  schema,
		coercer: conf.Coercers.Slice, // default coercer
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Validates a slice
func (v *SliceSchema[T]) Validate(data *[]T, options ...ExecOption) ZogIssueList {
	errs := p.NewErrsList()
	defer errs.Free()

	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range options {
		opt(ctx)
	}
	path := p.NewPathBuilder()
	defer path.Free()
	sctx := ctx.NewSchemaCtx(data, data, path, v.getType())
	defer sctx.Free()
	v.validate(sctx)
	return errs.List
}

// Internal function to validate the data
func (v *SliceSchema[T]) validate(ctx *p.SchemaCtx) {

	sliceRefVal := reflect.ValueOf(ctx.ValPtr)
	if !sliceRefVal.IsValid() || sliceRefVal.Kind() != reflect.Pointer {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not a pointer to slice
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("pointer to slice", ctx.ValPtr, "validating a slice schema"))
		return
	}
	refVal := sliceRefVal.Elem() // we use this to set the value to the ptr. But we still reference the ptr everywhere. This is correct even if it seems confusing.
	if !refVal.IsValid() || refVal.Kind() != reflect.Slice {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not a slice
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("slice", ctx.ValPtr, "validating a slice schema"))
		return
	}
	// 2. cast data to string & handle default/required
	isZeroVal := p.IsZeroValue(ctx.ValPtr)

	if isZeroVal || refVal.Len() == 0 {
		if v.defaultFunc != nil {
			refVal.Set(reflect.ValueOf(v.defaultFunc()))
		} else if v.required == nil {
			return
		} else {
			// REQUIRED & ZERO VALUE
			ctx.AddIssue(ctx.IssueFromTest(v.required, ctx.ValPtr))
			return
		}
	}

	// 3.1 tests for slice items
	subCtx := ctx.NewValidateSchemaCtx(ctx.ValPtr, ctx.Path, v.schema.getType())
	defer subCtx.Free()
	for idx := 0; idx < refVal.Len(); idx++ {
		item := refVal.Index(idx).Addr().Interface()
		k := fmt.Sprintf("[%d]", idx)
		subCtx.ValPtr = item
		subCtx.Path.Push(&k)
		subCtx.Exit = false
		subCtx.CanCatch = false
		v.schema.validate(subCtx)
		subCtx.Path.Pop()
	}

	for _, processor := range v.processors {
		ctx.Processor = processor
		processor.ZProcess(ctx.ValPtr, ctx)
		if ctx.Exit {
			// can catch here
			return
		}
	}
}

// Parse decodes the input into a slice of T.
func (v *SliceSchema[T]) Parse(data any, dest *[]T, options ...ExecOption) ZogIssueList {
	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range options {
		opt(ctx)
	}
	path := p.NewPathBuilder()
	defer path.Free()
	sctx := ctx.NewSchemaCtx(data, dest, path, v.getType())
	defer sctx.Free()
	v.process(sctx)

	return errs.List
}

// Internal function to process the data
func (v *SliceSchema[T]) process(ctx *p.SchemaCtx) {

	// 2. cast data to string & handle default/required
	isZeroVal := p.IsParseZeroValue(ctx.Data, ctx)
	var refVal reflect.Value

	if isZeroVal {
		if v.defaultFunc != nil {
			refVal = reflect.ValueOf(v.defaultFunc())
		} else if v.required == nil {
			return
		} else {
			// REQUIRED & ZERO VALUE
			ctx.AddIssue(ctx.IssueFromTest(v.required, ctx.Data))
			return
		}
	} else {
		// make sure val is a slice if not try to make it one
		v, err := v.coercer(ctx.Data)
		if err != nil {
			ctx.AddIssue(ctx.IssueFromCoerce(err))
			return
		}
		refVal = reflect.ValueOf(v)
	}

	destPtrVal := reflect.ValueOf(ctx.ValPtr)
	if !destPtrVal.IsValid() || destPtrVal.Kind() != reflect.Pointer {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not a pointer to slice
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("pointer to slice", ctx.ValPtr, "processing a slice schema"))
		return
	}
	destVal := destPtrVal.Elem()
	if !destVal.IsValid() || destVal.Kind() != reflect.Slice {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not a slice
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("slice", ctx.ValPtr, "processing a slice schema"))
		return
	}
	destVal.Set(reflect.MakeSlice(destVal.Type(), refVal.Len(), refVal.Len()))

	// 3.1 tests for slice items
	subCtx := ctx.NewSchemaCtx(ctx.Data, ctx.ValPtr, ctx.Path, v.schema.getType())
	defer subCtx.Free()
	for idx := 0; idx < refVal.Len(); idx++ {
		item := refVal.Index(idx).Interface()
		ptr := destVal.Index(idx).Addr().Interface()
		k := fmt.Sprintf("[%d]", idx)
		subCtx.Data = item
		subCtx.ValPtr = ptr
		subCtx.Path.Push(&k)
		subCtx.Exit = false
		subCtx.CanCatch = false
		v.schema.process(subCtx)
		subCtx.Path.Pop()
	}

	for _, processor := range v.processors {
		ctx.Processor = processor
		processor.ZProcess(ctx.ValPtr, ctx)
		if ctx.Exit {
			return
		}
	}

}

// Adds transform function to schema.
func (v *SliceSchema[T]) Transform(fn Transform[*[]T]) *SliceSchema[T] {
	v.processors = append(v.processors, adaptTransform(fn))
	return v
}

// !MODIFIERS

// marks field as required
func (v *SliceSchema[T]) Required(options ...TestOption) *SliceSchema[T] {
	r := p.Required[any]()
	for _, opt := range options {
		opt(&r)
	}
	v.required = &r
	return v
}

// marks field as optional
func (v *SliceSchema[T]) Optional() *SliceSchema[T] {
	v.required = nil
	return v
}

// sets the default value
func (v *SliceSchema[T]) Default(val []T) *SliceSchema[T] {
	return v.DefaultFunc(func() []T {
		return val
	})
}

// sets the default value using a function
func (v *SliceSchema[T]) DefaultFunc(defaultFunc func() []T) *SliceSchema[T] {
	v.defaultFunc = defaultFunc
	return v
}

// NOT IMPLEMENTED YET
// sets the catch value (i.e the value to use if the validation fails)
// func (v *SliceSchema[T]) Catch(val string) *SliceSchema[T] {
// 	v.catch = &val
// 	return v
// }

// !TESTS

// custom test function call it -> schema.Test(t z.Test)
func (v *SliceSchema[T]) Test(t Test[*[]T]) *SliceSchema[T] {
	v.processors = append(v.processors, adaptTest(t))
	return v
}

// Create a custom test function for the schema. This is similar to Zod's `.refine()` method.
func (v *SliceSchema[T]) TestFunc(fn BoolTFunc[*[]T], opts ...TestOption) *SliceSchema[T] {
	return v.Test(TestFunc("", fn, opts...))
}

// Minimum number of items
func (v *SliceSchema[T]) Min(n int, options ...TestOption) *SliceSchema[T] {
	t, fn := sliceMin(n)

	return v.addTest(&t, fn, options...)
}

// Maximum number of items
func (v *SliceSchema[T]) Max(n int, options ...TestOption) *SliceSchema[T] {
	t, fn := sliceMax(n)

	return v.addTest(&t, fn, options...)
}

// Exact number of items
func (v *SliceSchema[T]) Len(n int, options ...TestOption) *SliceSchema[T] {
	t, fn := sliceLength(n)

	return v.addTest(&t, fn, options...)
}

// Slice contains a specific value
func (v *SliceSchema[T]) Contains(value T, options ...TestOption) *SliceSchema[T] {
	fn := func(val any, ctx Ctx) bool {
		rv := reflect.ValueOf(val).Elem()
		if rv.Kind() != reflect.Slice {
			return false
		}
		for idx := 0; idx < rv.Len(); idx++ {
			v := rv.Index(idx).Interface()

			if reflect.DeepEqual(v, value) {
				return true
			}
		}

		return false
	}
	t := &p.Test[any]{
		IssueCode: zconst.IssueCodeContains,
		Params: map[string]any{
			zconst.IssueCodeContains: value,
		},
	}

	return v.addTest(t, fn, options...)
}

func sliceMin(n int) (p.Test[any], p.BoolTFunc[any]) {
	fn := func(val any, ctx Ctx) bool {
		rv := reflect.ValueOf(val).Elem()
		if rv.Kind() != reflect.Slice {
			return false
		}
		return rv.Len() >= n
	}

	t := p.Test[any]{
		IssueCode: zconst.IssueCodeMin,
		Params:    make(map[string]any, 1),
	}
	t.Params[zconst.IssueCodeMin] = n
	return t, fn
}

func sliceMax(n int) (p.Test[any], p.BoolTFunc[any]) {
	fn := func(val any, ctx Ctx) bool {
		rv := reflect.ValueOf(val).Elem()
		if rv.Kind() != reflect.Slice {
			return false
		}
		return rv.Len() <= n
	}

	t := p.Test[any]{
		IssueCode: zconst.IssueCodeMax,
		Params:    make(map[string]any, 1),
	}
	t.Params[zconst.IssueCodeMax] = n
	return t, fn
}
func sliceLength(n int) (p.Test[any], p.BoolTFunc[any]) {
	fn := func(val any, ctx Ctx) bool {
		rv := reflect.ValueOf(val).Elem()
		if rv.Kind() != reflect.Slice {
			return false
		}
		return rv.Len() == n
	}
	t := p.Test[any]{
		IssueCode: zconst.IssueCodeLen,
		Params:    make(map[string]any, 1),
	}
	t.Params[zconst.IssueCodeLen] = n
	return t, fn
}

func (v *SliceSchema[T]) Not() NotSliceSchema[T] {
	v.isNot = true
	return v
}

func (v *SliceSchema[T]) addTest(t *p.Test[any], fn p.BoolTFunc[any], options ...TestOption) *SliceSchema[T] {
	if v.isNot {
		p.TestNotFuncFromBool(fn, t)
		t.IssueCode = zconst.NotIssueCode(t.IssueCode)
		v.isNot = false
	} else {
		p.TestFuncFromBool(fn, t)
	}

	for _, opt := range options {
		opt(t)
	}

	v.processors = append(v.processors, t)
	return v
}

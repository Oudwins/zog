package zog

import (
	"github.com/Oudwins/zog/conf"
	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/pkgs/internals/weakmap"
	"github.com/Oudwins/zog/zconst"
)

var _ PrimitiveZogSchema[bool] = &BoolSchema[bool]{}

type BoolSchema[T ~bool] struct {
	processors  []p.ZProcessor[*T]
	defaultFunc func() T
	required    *p.Test[*T]
	catchFunc   func() T
	coercer     CoercerFunc
}

// ! INTERNALS

// Returns the type of the schema
func (v *BoolSchema[T]) getType() zconst.ZogType {
	return zconst.TypeBool
}

// Sets the coercer for the schema
func (v *BoolSchema[T]) setCoercer(c CoercerFunc) {
	v.coercer = c
}

func (v *BoolSchema[T]) metaRef() weakmap.Ref {
	return weakmap.NewRef(v)
}

// ! USER FACING FUNCTIONS

// Returns a new Bool Shape
func Bool(opts ...SchemaOption) *BoolSchema[bool] {
	b := &BoolSchema[bool]{
		coercer: conf.Coercers.Bool, // default coercer
	}
	for _, opt := range opts {
		opt(b)
	}
	return b
}

func BoolLike[T ~bool](opts ...SchemaOption) *BoolSchema[T] {
	s := &BoolSchema[T]{
		coercer: func(data any) (any, error) {
			x, err := conf.Coercers.Bool(data)
			if err != nil {
				return nil, err
			}
			return T(x.(bool)), nil
		},
	}
	for _, opt := range opts {
		opt(s)
	}

	return s
}

// Parse data into destination pointer
func (v *BoolSchema[T]) Parse(data any, dest *T, options ...ExecOption) ZogIssueList {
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
func (v *BoolSchema[T]) process(ctx *p.SchemaCtx) {
	primitiveParsing(ctx, v.processors, v.defaultFunc, v.required, v.catchFunc, v.coercer, p.IsParseZeroValue)
}

// Validate data against schema
func (v *BoolSchema[T]) Validate(val *T, options ...ExecOption) ZogIssueList {
	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range options {
		opt(ctx)
	}

	path := p.NewPathBuilder()
	defer path.Free()
	sctx := ctx.NewSchemaCtx(val, val, path, v.getType())
	defer sctx.Free()
	v.validate(sctx)
	return errs.List
}

// Internal function to validate data
func (v *BoolSchema[T]) validate(ctx *p.SchemaCtx) {
	primitiveValidation(ctx, v.processors, v.defaultFunc, v.required, v.catchFunc)
}

// GLOBAL METHODS

func (v *BoolSchema[T]) Test(t Test[*T]) *BoolSchema[T] {
	x := p.Test[*T](t)
	v.processors = append(v.processors, &x)
	return v
}

// Create a custom test function for the schema. This is similar to Zod's `.refine()` method.
func (v *BoolSchema[T]) TestFunc(testFunc BoolTFunc[*T], options ...TestOption) *BoolSchema[T] {
	return v.Test(TestFunc("", testFunc, options...))
}

// Adds a transform function to the schema. Runs in the order it is called (i.e schema.True().Transform(...) will run the transform after the True test)
func (v *BoolSchema[T]) Transform(transform Transform[*T]) *BoolSchema[T] {
	v.processors = append(v.processors, &p.TransformProcessor[*T]{Transform: p.Transform[*T](transform)})
	return v
}

// ! MODIFIERS
// marks field as required
func (v *BoolSchema[T]) Required(options ...TestOption) *BoolSchema[T] {
	r := p.Required[*T]()
	for _, opt := range options {
		opt(&r)
	}
	v.required = &r
	return v
}

// marks field as optional
func (v *BoolSchema[T]) Optional() *BoolSchema[T] {
	v.required = nil
	return v
}

// sets the default value
func (v *BoolSchema[T]) Default(val T) *BoolSchema[T] {
	return v.DefaultFunc(func() T {
		return val
	})
}

// sets the default value using a function
func (v *BoolSchema[T]) DefaultFunc(defaultFunc func() T) *BoolSchema[T] {
	v.defaultFunc = defaultFunc
	return v
}

// sets the catch value (i.e the value to use if the validation fails)
func (v *BoolSchema[T]) Catch(val T) *BoolSchema[T] {
	return v.CatchFunc(func() T {
		return val
	})
}

// sets the catch value (i.e the value to use if the validation fails) using a function
func (v *BoolSchema[T]) CatchFunc(catchFunc func() T) *BoolSchema[T] {
	v.catchFunc = catchFunc
	return v
}

// UNIQUE METHODS

func (v *BoolSchema[T]) True() *BoolSchema[T] {
	t, fn := p.EQ(T(true))

	return v.addTest(&t, fn)
}

func (v *BoolSchema[T]) False() *BoolSchema[T] {
	t, fn := p.EQ(T(false))

	return v.addTest(&t, fn)
}

func (v *BoolSchema[T]) EQ(val T) *BoolSchema[T] {
	t, fn := p.EQ(val)

	return v.addTest(&t, fn)
}

func (v *BoolSchema[T]) addTest(t *p.Test[*T], fn p.BoolTFunc[*T]) *BoolSchema[T] {
	p.TestFuncFromBool(fn, t)
	v.processors = append(v.processors, t)
	return v
}

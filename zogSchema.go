package zog

import (
	"reflect"

	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/pkgs/internals/weakmap"
	zss "github.com/Oudwins/zog/pkgs/zss/core"
	"github.com/Oudwins/zog/zconst"
)

// The ZogSchema is the interface all schemas must implement
// Use SchemaFor[T] to preserve the destination when composing schemas.
type ZogSchema interface {
	process(ctx *p.SchemaCtx)
	validate(ctx *p.SchemaCtx)
	getType() zconst.ZogType
	setCoercer(c CoercerFunc)
	// metaRef identifies the schema in metadata registries. Types that embed a schema must define their own,
	// otherwise they share the embedded schema's metadata.
	metaRef() weakmap.Ref
	toZSS(*ZSSSerializeCtx) *zss.ZSSSchema
}

// ComplexZogSchema is a schema with a dynamic Parse destination.
type ComplexZogSchema interface {
	ZogSchema
	Parse(val any, dest any, options ...ExecOption) ZogIssueList
}

// This is a common interface for all primitive schemas (i.e strings, numbers, booleans, time.Time...)
// You can use this to pass any primitive schema around
type PrimitiveZogSchema[T p.ZogPrimitive] interface {
	ZogSchema
	Parse(val any, dest *T, options ...ExecOption) ZogIssueList
}

// Shape Parts Export

// Function signature for transforms. Takes the value pointer and the context and returns an optional error.
type Transform[T any] p.Transform[T]

// Function signature for issue formatters. Takes the issue and the context and returns the formatted issue.
type IssueFmtFunc = p.IssueFmtFunc

// Function signature for tests. Takes the value and the context and returns a boolean.
// This used to be a function you could pass to the schema.Test method -> `s.Test(z.TFunc(fn))`. But that has been deprecated. Use `schema.TFunc(fn)` instead.
type TFunc[T any] p.TFunc[T]

// Function signature for bool tests. Takes the value and the context and returns a boolean. This is the function passed to the TestFunc method.
type BoolTFunc[T any] p.BoolTFunc[T]

// Creates a reusable testFunc you can add to schemas by doing schema.Test(z.TestFunc()). Has the same API as schema.TestFunc() so it is recommended you use that one for non reusable tests.
func TestFunc[T any](IssueCode zconst.ZogIssueCode, fn BoolTFunc[T], options ...p.TestOption) Test[T] {
	return Test[T](*p.NewTestFunc(IssueCode, p.BoolTFunc[T](fn), options...))
}

// Typed callbacks share the existing processor lists. Embedding the original
// processors keeps their test options and serialization metadata intact.
type testAdapter[T any] struct{ p.Test[*T] }

func adaptTest[T any](t Test[*T]) *testAdapter[T] {
	return &testAdapter[T]{p.Test[*T](t)}
}

func (a *testAdapter[T]) ZProcess(value any, ctx Ctx) {
	if dest := callbackDestination[T](value, ctx); dest != nil {
		a.Test.ZProcess(dest, ctx)
	}
}

type transformAdapter[T any] struct{ p.TransformProcessor[*T] }

func adaptTransform[T any](fn Transform[*T]) *transformAdapter[T] {
	return &transformAdapter[T]{p.TransformProcessor[*T]{Transform: p.Transform[*T](fn)}}
}

func (a *transformAdapter[T]) ZProcess(value any, ctx Ctx) {
	if dest := callbackDestination[T](value, ctx); dest != nil {
		a.TransformProcessor.ZProcess(dest, ctx)
	}
}

func callbackDestination[T any](value any, ctx Ctx) *T {
	dest, ok := value.(*T)
	if !ok {
		// A dynamic shape can target a named slice or map. Convert the pointer
		// so a transform that replaces the container updates the original field.
		v := reflect.ValueOf(value)
		if target := reflect.TypeFor[*T](); v.Kind() == reflect.Pointer && v.CanConvert(target) {
			dest = v.Convert(target).Interface().(*T)
		}
	}
	if dest == nil {
		c := ctx.(*p.SchemaCtx)
		c.ExecCtx.AddIssue(c.IssueFromInvalidType("pointer matching callback destination", value, "running a typed callback"))
		c.Exit = true
	}
	return dest
}

// ! PRIMITIVE PROCESSING -> Not userspace code

func primitiveParsing[T p.ZogPrimitive](ctx *p.SchemaCtx, processors []p.ZProcessor[*T], defaultFunc func() T, required *p.Test[*T], catchFunc func() T, coercer CoercerFunc, isZeroFunc p.IsZeroValueFunc) {
	ctx.CanCatch = catchFunc != nil

	destPtr, ok := ctx.ValPtr.(*T)
	if !ok {
		ctx.Errors.Add(ctx.IssueFromInvalidType("pointer matching primitive schema type", ctx.ValPtr, "parsing a primitive schema"))
		return
	}

	// 2. cast data to string & handle default/required
	isZeroVal := isZeroFunc(ctx.Data, ctx)
	if isZeroVal {
		if defaultFunc != nil {
			*destPtr = defaultFunc()
		} else if required == nil {
			// This handles optional case
			return
		} else {
			// is required & zero value
			// required
			if ctx.CanCatch {
				*destPtr = catchFunc()
				return
			} else {
				ctx.AddIssue(ctx.IssueFromTest(required, *destPtr))
				return
			}
		}
	} else {
		v, err := coercer(ctx.Data)
		if err != nil {
			if ctx.CanCatch {
				*destPtr = catchFunc()
				return
			}
			ctx.AddIssue(ctx.IssueFromCoerce(err))
			return
		}
		x, ok := v.(T)
		if !ok {
			p.Panicf(p.PanicTypeCastCoercer, ctx.String(), ctx.DType, v)
		}
		*destPtr = x
	}

	for _, processor := range processors {
		ctx.Processor = processor
		processor.ZProcess(destPtr, ctx)
		if ctx.Exit {
			if ctx.CanCatch {
				*destPtr = catchFunc()
				return
			}
			return
		}
	}
}

func primitiveValidation[T p.ZogPrimitive](ctx *p.SchemaCtx, processors []p.ZProcessor[*T], defaultFunc func() T, required *p.Test[*T], catchFunc func() T) {
	ctx.CanCatch = catchFunc != nil

	valPtr, ok := ctx.ValPtr.(*T)
	if !ok {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not of type *T
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("pointer matching primitive schema type", ctx.ValPtr, "validating a primitive schema"))
		return
	}

	// 2. cast data to string & handle default/required
	// Warning. This uses generic IsZeroValue because for Validate we treat zero values as invalid for required fields. This is different from Parse.
	isZeroVal := p.IsZeroValue(*valPtr)

	if isZeroVal {
		if defaultFunc != nil {
			*valPtr = defaultFunc()
		} else if required == nil {
			// This handles optional case
			return
		} else {
			// is required & zero value
			// required
			if ctx.CanCatch {
				*valPtr = catchFunc()
				return
			} else {
				ctx.AddIssue(ctx.IssueFromTest(required, *valPtr))
				return
			}
		}
	}

	for _, processor := range processors {
		ctx.Processor = processor
		processor.ZProcess(valPtr, ctx)
		if ctx.Exit {
			if ctx.CanCatch {
				*valPtr = catchFunc()
				return
			}
			return
		}
	}
}

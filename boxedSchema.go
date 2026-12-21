package zog

import (
	"reflect"

	"github.com/Oudwins/zog/conf"
	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
)

type CreateBoxFunc[T any, B any] func(data T, ctx Ctx) (B, error)
type UnboxFunc[B any, T any] func(data B, ctx Ctx) (T, error)

var _ ComplexZogSchema = &BoxedSchema[any, any]{}

type BoxedSchema[B any, T any] struct {
	schema ZogSchema
	unbox  UnboxFunc[B, T]
	box    CreateBoxFunc[T, B]
}

func Boxed[B any, T any](schema ZogSchema, unboxFunc UnboxFunc[B, T], boxFunc CreateBoxFunc[T, B]) *BoxedSchema[B, T] {
	return &BoxedSchema[B, T]{schema: schema, unbox: unboxFunc, box: boxFunc}
}

func (s *BoxedSchema[B, T]) Parse(data any, dest any, options ...ExecOption) ZogIssueList {
	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range options {
		opt(ctx)
	}
	path := p.NewPathBuilder()
	defer path.Free()
	sctx := ctx.NewSchemaCtx(data, dest, path, s.getType())
	defer sctx.Free()
	s.process(sctx)
	return errs.List
}

func (s *BoxedSchema[B, T]) Validate(dest *B, options ...ExecOption) ZogIssueList {
	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range options {
		opt(ctx)
	}
	path := p.NewPathBuilder()
	defer path.Free()
	var data any
	if dest != nil {
		data = *dest
	}
	sctx := ctx.NewSchemaCtx(data, dest, path, s.getType())
	defer sctx.Free()
	s.validate(sctx)
	return errs.List
}

func isNilBox(value any) bool {
	box := reflect.ValueOf(value)
	return !box.IsValid() || (box.Kind() == reflect.Pointer && box.IsNil())
}

func (s *BoxedSchema[B, T]) validate(ctx *p.SchemaCtx) {
	boxPtr, ok := ctx.ValPtr.(*B)
	if !ok || boxPtr == nil {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not of type *B
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("pointer matching boxed schema type", ctx.ValPtr, "validating a boxed schema"))
		return
	}
	if isNilBox(*boxPtr) {
		ctx.Data = *boxPtr
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("non-nil box", *boxPtr, "validating a boxed schema"))
		return
	}
	unboxed, err := s.unbox(*boxPtr, ctx)
	if err != nil {
		ctx.AddIssue(ctx.IssueFromUnknownError(err))
		return
	}
	ctx.Data = &unboxed
	ctx.ValPtr = &unboxed
	s.schema.validate(ctx)

	// Re-box and propagate back
	if s.box != nil {
		newBox, err := s.box(unboxed, ctx)
		if err != nil {
			ctx.AddIssue(ctx.IssueFromUnknownError(err))
			return
		}
		*boxPtr = newBox
	}
}

func (s *BoxedSchema[B, T]) process(ctx *p.SchemaCtx) {
	boxPtr, ok := ctx.ValPtr.(*B)
	if !ok || boxPtr == nil {
		// We have to go directly to the exec context as that is what formats. We cannot use ctx because it will try to catch the issue and this is an uncatchable issue
		// since we cannot set the value as its not of type *B
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("pointer matching boxed schema type", ctx.ValPtr, "processing a boxed schema"))
		return
	}

	// 1. Handle ctx.Data - could be B, *B, or raw data
	var innerData any
	switch d := ctx.Data.(type) {
	case B:
		if isNilBox(d) {
			ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("non-nil box", d, "processing a boxed schema"))
			return
		}
		unboxed, err := s.unbox(d, ctx)
		if err != nil {
			ctx.AddIssue(ctx.IssueFromUnknownError(err))
			return
		}
		innerData = unboxed
	case *B:
		if d == nil || isNilBox(*d) {
			ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("non-nil box", d, "processing a boxed schema"))
			return
		}
		unboxed, err := s.unbox(*d, ctx)
		if err != nil {
			ctx.AddIssue(ctx.IssueFromUnknownError(err))
			return
		}
		innerData = unboxed
	default:
		// Raw data - pass directly to inner schema
		innerData = d
	}

	// 2. Create temporary T for inner schema and pass data
	var inner T
	ctx.Data = innerData
	ctx.ValPtr = &inner

	// 3. Process through inner schema (keeps pointer to inner)
	s.schema.process(ctx)

	// 4. Re-box and set to original destination
	if s.box != nil {
		newBox, err := s.box(inner, ctx)
		if err != nil {
			ctx.AddIssue(ctx.IssueFromUnknownError(err))
			return
		}
		*boxPtr = newBox
	}
	// TODO maybe some kind of flag that you executed process with boxFunc is nil
}

func (s *BoxedSchema[B, T]) getType() zconst.ZogType {
	return s.schema.getType()
}

func (s *BoxedSchema[B, T]) setCoercer(c CoercerFunc) {
	s.schema.setCoercer(c)
}

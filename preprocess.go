package zog

import (
	"fmt"

	"github.com/Oudwins/zog/conf"
	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
)

type PreprocessSchema[F any, T any] struct {
	schema SchemaFor[T]
	fn     func(data F, ctx Ctx) (out T, err error)
}

// Preprocess transforms input into the destination type of the inner schema.
func Preprocess[F any, T any](fn func(data F, ctx Ctx) (out T, err error), schema SchemaFor[T]) *PreprocessSchema[F, T] {
	return &PreprocessSchema[F, T]{fn: fn, schema: schema}
}

func (s *PreprocessSchema[F, T]) process(ctx *p.SchemaCtx) {
	v, ok := ctx.Data.(F)
	if !ok {
		ctx.AddIssue(ctx.IssueFromCoerce(fmt.Errorf("preprocess expected %T but got %T", v, ctx.Data)))
		return
	}
	out, err := s.fn(v, ctx)
	if err != nil {
		ctx.AddIssue(ctx.IssueFromUnknownError(err))
		return
	}
	ctx.Data = p.UnwrapPtr(out)
	s.schema.process(ctx)
}

func (s *PreprocessSchema[F, T]) validate(ctx *p.SchemaCtx) {
	dest, ok := ctx.ValPtr.(*T)
	if !ok || dest == nil {
		ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("pointer matching preprocess destination", ctx.ValPtr, "validating a preprocessed schema"))
		return
	}
	// Preserve pointer inputs (including any) and allow value callbacks too.
	v, ok := ctx.ValPtr.(F)
	if !ok {
		v, ok = any(*dest).(F)
		if !ok {
			ctx.ExecCtx.AddIssue(ctx.IssueFromInvalidType("preprocess input type", ctx.ValPtr, "validating a preprocessed schema"))
			return
		}
	}
	out, err := s.fn(v, ctx)
	if err != nil {
		ctx.AddIssue(ctx.Issue().SetMessage(err.Error()))
		return
	}
	*dest = out
	s.schema.validate(ctx)
}

func (s *PreprocessSchema[F, T]) getType() zconst.ZogType {
	return s.schema.getType()
}

func (s *PreprocessSchema[F, T]) setCoercer(coercer CoercerFunc) {
	s.schema.setCoercer(coercer)
}

func (s *PreprocessSchema[F, T]) Parse(data F, destPtr *T, options ...ExecOption) ZogIssueList {
	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range options {
		opt(ctx)
	}
	path := p.NewPathBuilder()
	defer path.Free()
	sctx := ctx.NewSchemaCtx(data, destPtr, path, s.getType())
	defer sctx.Free()
	s.process(sctx)
	return errs.List
}

func (s *PreprocessSchema[F, T]) Validate(data *T, options ...ExecOption) ZogIssueList {
	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range options {
		opt(ctx)
	}
	path := p.NewPathBuilder()
	defer path.Free()
	sctx := ctx.NewSchemaCtx(data, data, path, s.getType())
	defer sctx.Free()
	s.validate(sctx)
	return errs.List
}

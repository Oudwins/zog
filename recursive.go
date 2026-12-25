package zog

import (
	"sync"

	"github.com/Oudwins/zog/conf"
	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/pkgs/internals/weakmap"
	zss "github.com/Oudwins/zog/pkgs/zss/core"
	"github.com/Oudwins/zog/zconst"
)

type lazySchema struct {
	innerSchema ZogSchema
	fn          func() ZogSchema
	once        sync.Once
	// built from self(updater): exported as its own def, since the updater may differ from (or mutate) the root
	edited bool
}

var _ ZogSchema = &lazySchema{}

func (l *lazySchema) get() ZogSchema {
	l.once.Do(func() {
		l.innerSchema = l.fn()
	})
	return l.innerSchema
}

func (l *lazySchema) process(ctx *p.SchemaCtx) {
	l.get().process(ctx)
}
func (l *lazySchema) validate(ctx *p.SchemaCtx) {
	l.get().validate(ctx)
}
func (l *lazySchema) getType() zconst.ZogType  { return l.get().getType() }
func (l *lazySchema) setCoercer(c CoercerFunc) { l.get().setCoercer(c) }
func (l *lazySchema) metaRef() weakmap.Ref     { return weakmap.NewRef(l) }
func (l *lazySchema) toZSS(ctx *ZSSSerializeCtx) *zss.ZSSSchema {
	inner := l.get().(ZSSSerializable)
	if inner == ctx.root && !l.edited {
		ref := zss.ZSSRootRef
		return &zss.ZSSSchema{Ref: &ref}
	}
	return ctx.refFor(inner, ctx.currentType)
}

func lazy(fn func() ZogSchema) *lazySchema {
	return &lazySchema{fn: fn}
}

type RecursiveSchemaUpdater[S ZogSchema] func(self S) S
type RecursiveSchema[S ZogSchema] func(updaters ...RecursiveSchemaUpdater[S]) *lazySchema

// Self returns a reference to the recursive schema. Updaters receive the
// concrete schema S, while the reference carries its destination T.
type Self[T any, S SchemaFor[T]] func(...RecursiveSchemaUpdater[S]) *LazySchema[T]

// StructSelf and UnionSelf let callers name just the model in a builder.
type StructSelf[T any] Self[T, *StructSchema[T]]
type UnionSelf[T any] Self[T, *UnionSchema[T]]

// LazySchema is a typed reference returned by self. Use it after the
// recursive builder returns. The first use resolves the schema once.
type LazySchema[T any] struct{ *lazySchema }

func (*LazySchema[T]) schemaType(*T) {}

func (l *LazySchema[T]) metaRef() weakmap.Ref { return weakmap.NewRef(l) }

// Parse parses data into dest using the referenced schema.
func (l *LazySchema[T]) Parse(data any, dest *T, opts ...ExecOption) ZogIssueList {
	return l.execute(data, dest, opts, ZogSchema.process)
}

// Validate checks dest using the referenced schema.
func (l *LazySchema[T]) Validate(dest *T, opts ...ExecOption) ZogIssueList {
	return l.execute(dest, dest, opts, ZogSchema.validate)
}

func (l *lazySchema) execute(data, dest any, opts []ExecOption, run func(ZogSchema, *p.SchemaCtx)) ZogIssueList {
	s := l.get()
	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	for _, opt := range opts {
		opt(ctx)
	}
	path := p.NewPathBuilder()
	defer path.Free()
	sctx := ctx.NewSchemaCtx(data, dest, path, s.getType())
	defer sctx.Free()
	run(s, sctx)
	return errs.List
}

func (RecursiveSchema[S]) bind(r RecursiveSchema[S]) RecursiveSchema[S] { return r }

func typedSelf[T any, S SchemaFor[T]](r RecursiveSchema[S]) func(...RecursiveSchemaUpdater[S]) *LazySchema[T] {
	return func(updaters ...RecursiveSchemaUpdater[S]) *LazySchema[T] {
		return &LazySchema[T]{r(updaters...)}
	}
}

func (Self[T, S]) bind(r RecursiveSchema[S]) Self[T, S] { return typedSelf(r) }

func (StructSelf[T]) bind(r RecursiveSchema[*StructSchema[T]]) StructSelf[T] {
	return typedSelf(r)
}

func (UnionSelf[T]) bind(r RecursiveSchema[*UnionSchema[T]]) UnionSelf[T] {
	return typedSelf(r)
}

// EXPERIMENTAL_RECURSIVE infers the concrete schema from the builder's return
// type. Its self parameter selects a typed or dynamic recursive reference.
func EXPERIMENTAL_RECURSIVE[S ZogSchema, R interface{ bind(RecursiveSchema[S]) R }](build func(R) S) S {
	var self S
	var ref R
	resolve := func(updaters ...RecursiveSchemaUpdater[S]) *lazySchema {
		l := lazy(func() ZogSchema {
			if len(updaters) > 0 {
				return updaters[0](self)
			}
			return self
		})
		l.edited = len(updaters) > 0
		return l
	}
	self = build(ref.bind(resolve))
	return self
}

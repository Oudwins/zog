package zog

import (
	"sync"

	p "github.com/Oudwins/zog/pkgs/internals"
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

type RecursiveSchemaUpdater[T ZogSchema] func(self T) T
type RecursiveSchema[T ZogSchema] func(updaters ...RecursiveSchemaUpdater[T]) *lazySchema
type RecursiveSchemaBuilder[T ZogSchema] func(self RecursiveSchema[T]) T

// Experimental API.
// Do not use unless you know what you are doing.
func EXPERIMENTAL_RECURSIVE[T ZogSchema](build RecursiveSchemaBuilder[T]) T {
	var self T
	var lazyBuilder RecursiveSchema[T] = func(updaters ...RecursiveSchemaUpdater[T]) *lazySchema {
		l := lazy(func() ZogSchema {
			if len(updaters) > 0 {
				return updaters[0](self)
			}
			return self
		})
		l.edited = len(updaters) > 0
		return l
	}
	self = build(lazyBuilder)
	return self
}

// RecursiveUnionSchema restricts every branch to the same destination type.
type RecursiveUnionSchema[T any] struct{ *UnionSchema }

func (*RecursiveUnionSchema[T]) schemaType(*T) {}

func (u *RecursiveUnionSchema[T]) Parse(data any, dst *T, opts ...ExecOption) ZogIssueList {
	return u.UnionSchema.Parse(data, dst, opts...)
}
func (u *RecursiveUnionSchema[T]) Validate(dst *T, opts ...ExecOption) ZogIssueList {
	return u.UnionSchema.Validate(dst, opts...)
}

type recursiveRef[T any] struct{ *lazySchema }

func (*recursiveRef[T]) schemaType(*T) {}

// EXPERIMENTAL_RECURSIVE_UNION builds a typed union whose branches may refer to the union itself.
func EXPERIMENTAL_RECURSIVE_UNION[T any](build func(self SchemaFor[T]) []SchemaFor[T]) *RecursiveUnionSchema[T] {
	u := &RecursiveUnionSchema[T]{}
	ref := &recursiveRef[T]{lazy(func() ZogSchema { return u })}
	schemas := build(ref)
	branches := make([]ZogSchema, len(schemas))
	for i, s := range schemas {
		branches[i] = s
	}
	u.UnionSchema = EXPERIMENTAL_UNION(branches)
	return u
}

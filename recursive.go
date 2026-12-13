package zog

import (
	"sync"
	"sync/atomic"

	p "github.com/Oudwins/zog/pkgs/internals"
	zss "github.com/Oudwins/zog/pkgs/zss/core"
	"github.com/Oudwins/zog/zconst"
)

type lazySchema struct {
	innerSchema ZogSchema
	fn          func() ZogSchema
	once        sync.Once
	// lazyResolutions value when this schema was resolved, 0 if unresolved
	resolvedAt atomic.Uint64
}

var _ ZogSchema = &lazySchema{}

// orders lazy schema resolutions so ZSS export can tell which ones happened during a pass
var lazyResolutions atomic.Uint64

func (l *lazySchema) get() ZogSchema {
	l.once.Do(func() {
		l.innerSchema = l.fn()
		l.resolvedAt.Store(lazyResolutions.Add(1))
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
	inner := l.get()
	// resolved during this pass (through any path, e.g. getType): its updater may have mutated schemas already exported
	if l.resolvedAt.Load() > ctx.passStart {
		*ctx.stale = true
	}
	return ctx.refFor(inner.(ZSSSerializable), ctx.currentType)
}

func lazy(fn func() ZogSchema) *lazySchema {
	return &lazySchema{fn: fn}
}

type RecursiveSchemaUpdater[T ZogSchema] func(self T) T
type RecursiveSchema[T ZogSchema] func(updaters ...RecursiveSchemaUpdater[T]) ZogSchema
type RecursiveSchemaBuilder[T ZogSchema] func(self RecursiveSchema[T]) T

// Experimental API.
// Do not use unless you know what you are doing.
func EXPERIMENTAL_RECURSIVE[T ZogSchema](build RecursiveSchemaBuilder[T]) T {
	var self T
	var lazyBuilder RecursiveSchema[T] = func(updaters ...RecursiveSchemaUpdater[T]) ZogSchema {
		return lazy(func() ZogSchema {
			if len(updaters) > 0 {
				return updaters[0](self)
			}
			return self
		})
	}
	self = build(lazyBuilder)
	return self
}

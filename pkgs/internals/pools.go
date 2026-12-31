package internals

import (
	"strings"
	"sync"
)

var ExecCtxPool = sync.Pool{
	New: func() any {
		return &ExecCtx{path: make(PathBuilder, 0, 5)}
	},
}

var SchemaCtxPool = sync.Pool{
	New: func() any {
		return &SchemaCtx{}
	},
}

var ZogIssuePool = sync.Pool{
	New: func() any {
		return &ZogIssue{}
	},
}

var StringBuilderPool = sync.Pool{
	New: func() any {
		sb := strings.Builder{}
		return &sb
	},
}

var KeyTrackerPool = sync.Pool{
	New: func() any {
		return &KeyTracker{}
	},
}

// Holds *zog.SchemaUnwrapper. It has no New func because internals cannot import zog, zog allocates when the pool is empty
var SchemaUnwrapperPool = sync.Pool{}

func NewStringBuilder() *strings.Builder {
	sb := StringBuilderPool.Get().(*strings.Builder)
	sb.Reset()
	return sb
}

func FreeStringBuilder(sb *strings.Builder) {
	StringBuilderPool.Put(sb)
}

func ClearPools() {
	ExecCtxPool = sync.Pool{
		New: func() any {
			return &ExecCtx{path: make(PathBuilder, 0, 5)}
		},
	}
	SchemaCtxPool = sync.Pool{
		New: func() any {
			return &SchemaCtx{}
		},
	}
	ZogIssuePool = sync.Pool{
		New: func() any {
			return &ZogIssue{}
		},
	}
	StringBuilderPool = sync.Pool{
		New: func() any {
			sb := strings.Builder{}
			return &sb
		},
	}
	KeyTrackerPool = sync.Pool{
		New: func() any {
			return &KeyTracker{}
		},
	}
	SchemaUnwrapperPool = sync.Pool{}
}

func Clear() {
	ClearPools()
}

package zog

import (
	"sync"

	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
)

// EXPERIMENTAL. PLEASE DO NOT USE UNLESS YOU KNOW WHAT YOU ARE DOING!
// SchemaUnwrapper exposes the unexported methods of a schema so packages outside of zog (i.e zhttp) can run schemas with their own execution context.
// Get one with EXPERIMENTAL_UNWRAP and call Free when you are done with it.
type SchemaUnwrapper struct {
	s ZogSchema
}

var schemaUnwrapperPool = sync.Pool{
	New: func() any {
		return &SchemaUnwrapper{}
	},
}

// EXPERIMENTAL. PLEASE DO NOT USE UNLESS YOU KNOW WHAT YOU ARE DOING!
// Returns a pooled SchemaUnwrapper for the schema. Call Free on it when you are done.
func EXPERIMENTAL_UNWRAP(s ZogSchema) *SchemaUnwrapper {
	u := schemaUnwrapperPool.Get().(*SchemaUnwrapper)
	u.s = s
	return u
}

// Parses ctx.Data into ctx.ValPtr with the schema
func (u *SchemaUnwrapper) Process(ctx *p.SchemaCtx) {
	u.s.process(ctx)
}

// Returns the type of the schema
func (u *SchemaUnwrapper) GetType() zconst.ZogType {
	return u.s.getType()
}

// Returns the unwrapper to the pool. Do not use it after calling Free
func (u *SchemaUnwrapper) Free() {
	u.s = nil
	schemaUnwrapperPool.Put(u)
}

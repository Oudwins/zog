package tutils

import (
	"github.com/Oudwins/zog/conf"
	"github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
)

func FakeContextFromValue(val any, schemaType zconst.ZogType) (*internals.SchemaCtx, *internals.ErrsList) {
	ctx := internals.NewExecCtx(conf.IssueFormatter)
	sctx := ctx.NewRootSchemaCtx(val, val, schemaType)

	return sctx, ctx.Errors
}

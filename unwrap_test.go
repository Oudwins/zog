package zog

import (
	"testing"

	"github.com/Oudwins/zog/conf"
	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

func TestUnwrapProcess(t *testing.T) {
	type User struct {
		Name string
	}
	schema := Ptr(Struct(Shape{
		"name": String().Required(),
	}))
	u := EXPERIMENTAL_UNWRAP(schema)
	defer u.Free()
	assert.Equal(t, zconst.TypeStruct, u.GetType())

	ctx := p.NewExecCtx(conf.IssueFormatter)

	var user *User
	sctx := ctx.NewRootSchemaCtx(map[string]any{"name": "John"}, &user, u.GetType())
	u.Process(sctx)

	assert.Empty(t, ctx.Finish())
	assert.Equal(t, "John", user.Name)
}

func TestUnwrapFreeClearsSchema(t *testing.T) {
	u := EXPERIMENTAL_UNWRAP(String())
	assert.Equal(t, zconst.TypeString, u.GetType())
	u.Free()
	assert.Nil(t, u.s)
}

func TestUnwrapAfterClearPools(t *testing.T) {
	p.ClearPools()
	u := EXPERIMENTAL_UNWRAP(String())
	defer u.Free()
	assert.Equal(t, zconst.TypeString, u.GetType())
}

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

	errs := p.NewErrsList()
	defer errs.Free()
	ctx := p.NewExecCtx(errs, conf.IssueFormatter)
	defer ctx.Free()
	path := p.NewPathBuilder()
	defer path.Free()

	var user *User
	sctx := ctx.NewSchemaCtx(map[string]any{"name": "John"}, &user, path, u.GetType())
	defer sctx.Free()
	u.Process(sctx)

	assert.Empty(t, errs.List)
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

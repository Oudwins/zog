package internals

import (
	"testing"

	"github.com/Oudwins/zog/zconst"
	"github.com/stretchr/testify/assert"
)

func newTestExecCtx() (*ExecCtx, *SchemaCtx) {
	c := NewExecCtx(func(e *ZogIssue, ctx Ctx) { e.SetMessage("formatted") })
	return c, c.NewRootSchemaCtx("data", "dest", zconst.TypeString)
}

func TestExecCtxFinishReturnsIssues(t *testing.T) {
	c, sctx := newTestExecCtx()
	key := "key"
	sctx.Path.Push(&key)
	issue := sctx.Issue()
	sctx.AddIssue(issue)
	assert.Equal(t, ZogIssueList{issue}, c.Finish())
	assert.Equal(t, "formatted", issue.Message)
	assert.Equal(t, []string{"key"}, issue.Path)
	assert.Equal(t, "data", issue.Value)
	assert.Equal(t, zconst.TypeString, issue.Dtype)
}

func TestExecCtxFinishDropsUserData(t *testing.T) {
	c, sctx := newTestExecCtx()
	c.Set("key", "value")
	sctx.Processor = "processor"
	sctx.AddIssue(sctx.Issue())
	c.Finish()
	assert.Nil(t, sctx.Data)
	assert.Nil(t, sctx.ValPtr)
	assert.Nil(t, sctx.Processor)
	assert.Nil(t, c.errs.List)
	assert.Empty(t, c.m)
}

// Everything a callback can still reach through a kept Ctx must be reset by the next call
func TestNewExecCtxResetsStateWrittenAfterFinish(t *testing.T) {
	reused := 0
	for range 100 {
		ClearPools()
		old, oldRoot := newTestExecCtx()
		old.Finish()
		key := "key"
		old.Set("key", "value")
		old.AddIssue(old.Issue())
		oldRoot.Path.Push(&key)
		oldRoot.Processor = "processor"
		oldRoot.CanCatch, oldRoot.Exit, oldRoot.HasCaught = true, true, true

		c, sctx := newTestExecCtx()
		if c == old { // the pool drops some objects under the race detector
			reused++
		}
		assert.False(t, c.HasErrored())
		assert.Nil(t, c.Get("key"))
		assert.Empty(t, *sctx.Path)
		assert.Equal(t, SchemaCtx{ExecCtx: c, Data: "data", ValPtr: "dest", Path: &c.path, DType: zconst.TypeString}, *sctx)
		c.Finish()
	}
	assert.Positive(t, reused)
}

func TestClearPoolsClearsExecCtxs(t *testing.T) {
	defer ClearPools()
	for range 100 {
		c, _ := newTestExecCtx()
		c.Finish()
	}
	ClearPools()
	// Without New, Get only returns what is still in the pool
	ExecCtxPool.New = nil
	assert.Nil(t, ExecCtxPool.Get())
}

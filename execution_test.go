package zog

import (
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	p "github.com/Oudwins/zog/pkgs/internals"
	"github.com/stretchr/testify/assert"
)

// entryPoint is a public Parse or Validate. run builds a schema with test as its only test and runs it on valid data.
type entryPoint struct {
	name string
	path string // of the issue reported when test fails
	run  func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList
}

type executionUser struct{ Name string }

func executionString(test func(ctx Ctx) bool) *StringSchema[string] {
	return String().TestFunc(func(val *string, ctx Ctx) bool { return test(ctx) })
}

func executionBoxed(test func(ctx Ctx) bool) *BoxedSchema[executionUser, string] {
	return Boxed(
		executionString(test),
		func(b executionUser, ctx Ctx) (string, error) { return b.Name, nil },
		func(s string, ctx Ctx) (executionUser, error) { return executionUser{s}, nil },
	)
}

func executionLazy(test func(ctx Ctx) bool) *LazySchema[string] {
	return &LazySchema[string]{lazy(func() ZogSchema { return executionString(test) })}
}

var parseEntryPoints = []entryPoint{
	{"Any", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest any
		return EXPERIMENTAL_ANY().TestFunc(func(val *any, ctx Ctx) bool { return test(ctx) }).Parse("a", &dest, options...)
	}},
	{"Bool", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest bool
		return Bool().TestFunc(func(val *bool, ctx Ctx) bool { return test(ctx) }).Parse(true, &dest, options...)
	}},
	{"Boxed", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest executionUser
		return executionBoxed(test).Parse("a", &dest, options...)
	}},
	{"CustomFunc", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest string
		return CustomFunc(func(val *string, ctx Ctx) bool { return test(ctx) }).Parse("a", &dest, options...)
	}},
	{"Lazy", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest string
		return executionLazy(test).Parse("a", &dest, options...)
	}},
	{"Map", `["k"]`, func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest map[string]string
		return EXPERIMENTAL_MAP(String(), executionString(test)).Parse(map[string]any{"k": "a"}, &dest, options...)
	}},
	{"Number", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest int
		return Int().TestFunc(func(val *int, ctx Ctx) bool { return test(ctx) }).Parse(1, &dest, options...)
	}},
	{"Preprocess", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest string
		return Preprocess(func(data string, ctx Ctx) (string, error) { return data, nil }, executionString(test)).Parse("a", &dest, options...)
	}},
	{"Ptr", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest *string
		return Ptr(executionString(test)).Parse("a", &dest, options...)
	}},
	{"Slice", "[0]", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest []string
		return Slice(executionString(test)).Parse([]any{"a"}, &dest, options...)
	}},
	{"String", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest string
		return executionString(test).Parse("a", &dest, options...)
	}},
	{"Struct", "name", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest executionUser
		return Struct(Shape{"name": executionString(test)}).Parse(map[string]any{"name": "a"}, &dest, options...)
	}},
	{"Time", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest time.Time
		return Time().TestFunc(func(val *time.Time, ctx Ctx) bool { return test(ctx) }).Parse(time.Unix(1, 0), &dest, options...)
	}},
	{"Union", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest string
		return EXPERIMENTAL_UNION([]SchemaFor[string]{executionString(test)}).Parse("a", &dest, options...)
	}},
	{"DynamicUnion", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var dest string
		return EXPERIMENTAL_UNION_DYNAMIC([]ZogSchema{executionString(test)}).Parse("a", &dest, options...)
	}},
}

func pass(ctx Ctx) bool { return true }
func fail(ctx Ctx) bool { return false }

func testReturnedIssuesAreNotReused(t *testing.T, entryPoints []entryPoint) {
	for _, e := range entryPoints {
		t.Run(e.name, func(t *testing.T) {
			first := e.run(fail)
			assert.Len(t, first, 1)
			snapshot, issue := slices.Clone(first), *first[0]
			for range 100 {
				issues := e.run(fail)
				assert.Len(t, issues, 1)
				assert.Equal(t, e.path, issues[0].PathString())
				assert.NotSame(t, first[0], issues[0])
			}
			assert.Equal(t, snapshot, first)
			assert.Equal(t, issue, *first[0])
		})
	}
}

func testKeptCtxDoesNotLeakIssues(t *testing.T, entryPoints []entryPoint) {
	for _, e := range entryPoints {
		t.Run(e.name, func(t *testing.T) {
			for range 100 {
				var kept Ctx
				issues := e.run(func(ctx Ctx) bool { kept = ctx; return false })
				kept.AddIssue(kept.Issue().SetMessage("late"))
				assert.Len(t, issues, 1)
				assert.Empty(t, e.run(pass))
			}
		})
	}
}

func testCtxValueDoesNotReachLaterCalls(t *testing.T, entryPoints []entryPoint) {
	for _, e := range entryPoints {
		t.Run(e.name, func(t *testing.T) {
			for range 100 {
				var got any
				read := func(ctx Ctx) bool { got = ctx.Get("key"); return true }
				e.run(read, WithCtxValue("key", "secret"))
				assert.Equal(t, "secret", got)
				e.run(read)
				assert.Nil(t, got)
			}
		})
	}
}

func testPanicDoesNotReuseState(t *testing.T, entryPoints []entryPoint) {
	defer p.ClearPools()
	for _, e := range entryPoints {
		t.Run(e.name, func(t *testing.T) {
			p.ClearPools()
			assert.PanicsWithValue(t, "boom", func() { e.run(func(ctx Ctx) bool { panic("boom") }) })
			// Without New, Get only returns what a call put back
			p.ExecCtxPool.New = nil
			assert.Nil(t, p.ExecCtxPool.Get())
		})
	}
}

func testNestedCalls(t *testing.T, entryPoints []entryPoint) {
	for _, outer := range entryPoints {
		for _, inner := range entryPoints {
			t.Run(outer.name+"/"+inner.name, func(t *testing.T) {
				var innerIssues ZogIssueList
				var innerValue, outerValue any
				issues := outer.run(func(ctx Ctx) bool {
					innerIssues = inner.run(func(ctx Ctx) bool { innerValue = ctx.Get("key"); return false })
					outerValue = ctx.Get("key")
					return false
				}, WithCtxValue("key", "outer"))
				assert.Len(t, issues, 1)
				assert.Equal(t, outer.path, issues[0].PathString())
				assert.Len(t, innerIssues, 1)
				assert.Equal(t, inner.path, innerIssues[0].PathString())
				assert.Nil(t, innerValue)
				assert.Equal(t, "outer", outerValue)
			})
		}
	}
}

func testConcurrentCalls(t *testing.T, entryPoints []entryPoint) {
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 50 {
				for _, e := range entryPoints {
					value := fmt.Sprint(i, "-", j, "-", e.name)
					issues := e.run(func(ctx Ctx) bool {
						ctx.AddIssue(ctx.Issue().SetMessage(ctx.Get("key").(string)))
						return true
					}, WithCtxValue("key", value))
					if assert.Len(t, issues, 1) {
						assert.Equal(t, value, issues[0].Message)
						assert.Equal(t, e.path, issues[0].PathString())
					}
				}
			}
		}()
	}
	wg.Wait()
}

func TestParseReturnedIssuesAreNotReused(t *testing.T) {
	testReturnedIssuesAreNotReused(t, parseEntryPoints)
}

func TestParseKeptCtxDoesNotLeakIssues(t *testing.T) {
	testKeptCtxDoesNotLeakIssues(t, parseEntryPoints)
}

func TestParseCtxValueDoesNotReachLaterCalls(t *testing.T) {
	testCtxValueDoesNotReachLaterCalls(t, parseEntryPoints)
}

func TestParsePanicDoesNotReuseState(t *testing.T) {
	testPanicDoesNotReuseState(t, parseEntryPoints)
}

func TestParseNestedCalls(t *testing.T) {
	testNestedCalls(t, parseEntryPoints)
}

func TestParseConcurrentCalls(t *testing.T) {
	testConcurrentCalls(t, parseEntryPoints)
}

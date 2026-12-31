package zog

import (
	"testing"
	"time"
)

var validateEntryPoints = []entryPoint{
	{"Any", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		var val any = "a"
		return EXPERIMENTAL_ANY().TestFunc(func(val *any, ctx Ctx) bool { return test(ctx) }).Validate(&val, options...)
	}},
	{"Bool", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		val := true
		return Bool().TestFunc(func(val *bool, ctx Ctx) bool { return test(ctx) }).Validate(&val, options...)
	}},
	{"Boxed", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		return executionBoxed(test).Validate(&executionUser{"a"}, options...)
	}},
	{"CustomFunc", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		val := "a"
		return CustomFunc(func(val *string, ctx Ctx) bool { return test(ctx) }).Validate(&val, options...)
	}},
	{"Lazy", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		val := "a"
		return executionLazy(test).Validate(&val, options...)
	}},
	{"Map", `["k"]`, func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		return EXPERIMENTAL_MAP(String(), executionString(test)).Validate(&map[string]string{"k": "a"}, options...)
	}},
	{"Number", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		val := 1
		return Int().TestFunc(func(val *int, ctx Ctx) bool { return test(ctx) }).Validate(&val, options...)
	}},
	{"Preprocess", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		val := "a"
		return Preprocess(func(data *string, ctx Ctx) (string, error) { return *data, nil }, executionString(test)).Validate(&val, options...)
	}},
	{"Ptr", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		val := "a"
		ptr := &val
		return Ptr(executionString(test)).Validate(&ptr, options...)
	}},
	{"Slice", "[0]", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		return Slice(executionString(test)).Validate(&[]string{"a"}, options...)
	}},
	{"String", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		val := "a"
		return executionString(test).Validate(&val, options...)
	}},
	{"Struct", "name", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		return Struct(Shape{"name": executionString(test)}).Validate(&executionUser{"a"}, options...)
	}},
	{"Time", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		val := time.Unix(1, 0)
		return Time().TestFunc(func(val *time.Time, ctx Ctx) bool { return test(ctx) }).Validate(&val, options...)
	}},
	{"Union", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		val := "a"
		return EXPERIMENTAL_UNION([]SchemaFor[string]{executionString(test)}).Validate(&val, options...)
	}},
	{"DynamicUnion", "", func(test func(ctx Ctx) bool, options ...ExecOption) ZogIssueList {
		val := "a"
		return EXPERIMENTAL_UNION_DYNAMIC([]ZogSchema{executionString(test)}).Validate(&val, options...)
	}},
}

func TestValidateReturnedIssuesAreNotReused(t *testing.T) {
	testReturnedIssuesAreNotReused(t, validateEntryPoints)
}

func TestValidateKeptCtxDoesNotLeakIssues(t *testing.T) {
	testKeptCtxDoesNotLeakIssues(t, validateEntryPoints)
}

func TestValidateCtxValueDoesNotReachLaterCalls(t *testing.T) {
	testCtxValueDoesNotReachLaterCalls(t, validateEntryPoints)
}

func TestValidatePanicDoesNotReuseState(t *testing.T) {
	testPanicDoesNotReuseState(t, validateEntryPoints)
}

func TestValidateNestedCalls(t *testing.T) {
	testNestedCalls(t, validateEntryPoints)
}

func TestValidateConcurrentCalls(t *testing.T) {
	testConcurrentCalls(t, validateEntryPoints)
}

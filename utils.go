package zog

import (
	"github.com/Oudwins/zog/conf"
	p "github.com/Oudwins/zog/pkgs/internals"
)

// ! Passing Types through

// This is the context that is passed through an entire execution of `schema.Parse()` or `schema.Validate()`.
// You can use it to pass a key/value for a specific execution. More about context in the [docs](https://zog.dev/context)
type Ctx = p.Ctx

// This is a type for the ZogIssue type. It is the type of all the errors returned from zog.
type ZogIssue = p.ZogIssue

// ZogIssueList is the type returned by all schema Parse/Validate operations.
// It is a slice of pointers to ZogIssue.
type ZogIssueList = p.ZogIssueList

type CoercerFunc = conf.CoercerFunc

// Every Parse and Validate starts with newExecCtx and returns the issues from ctx.Finish
func newExecCtx(options []ExecOption) *p.ExecCtx {
	ctx := p.NewExecCtx(conf.IssueFormatter)
	for _, opt := range options {
		opt(ctx)
	}
	return ctx
}

// ! TESTS

// Test is the test object. It is the struct that represents an individual validation. For example `z.String().Min(3)` is a test that checks if the string is at least 3 characters long.
type Test[T any] p.Test[T]

type issueHelpers struct {
}

var Issues = issueHelpers{}

// FlattenPath converts a slice of path segments into a flattened string path.
//
// Example:
//
//	path := Issues.FlattenPath([]string{"user", "name"})
//	// Before: []string{"user", "name"}
//	// After:  "user.name"
func (i *issueHelpers) FlattenPath(path []string) string {
	return p.FlattenPath(path)
}

// Flatten converts a ZogIssueList into a map of flattened paths to error messages.
//
// Example:
//
//	errs := ZogIssueList{
//		{Path: []string{"user", "name"}, Message: "must be at least 3 characters"},
//		{Path: []string{"user", "email"}, Message: "invalid email format"},
//		{Path: nil, Message: "validation failed"},
//	}
//	flattened := Issues.Flatten(errs)
//	// Before: ZogIssueList with paths []string{"user", "name"}, []string{"user", "email"}, nil
//	// After:  map[string][]string{
//	//   "user.name":  []string{"must be at least 3 characters"},
//	//   "user.email": []string{"invalid email format"},
//	//   "zconst.ISSUE_KEY_ROOT": []string{"validation failed"},
//	// }
func (i *issueHelpers) Flatten(issues ZogIssueList) map[string][]string {
	return p.Flatten(issues)
}

// FlattenAndCollect flattens issues and returns them to the pool for reuse.
//
// Example:
//
//	errs := ZogIssueList{
//		{Path: []string{"user", "name"}, Message: "must be at least 3 characters"},
//	}
//	flattened := Issues.FlattenAndCollect(errs)
//	// Before: ZogIssueList with issues
//	// After:  map[string][]string{"user.name": []string{"must be at least 3 characters"}}
//	//         Issues are now returned to the pool and can be reused
func (i *issueHelpers) FlattenAndCollect(issues ZogIssueList) map[string][]string {
	flattened := i.Flatten(issues)
	i.Collect(issues)
	return flattened
}

// GroupByFlattenedPath groups issues by their flattened path.
//
// Example:
//
//	errs := ZogIssueList{
//		{Path: []string{"user", "name"}, Message: "must be at least 3 characters"},
//		{Path: []string{"user", "name"}, Message: "cannot be empty"},
//		{Path: []string{"user", "email"}, Message: "invalid email format"},
//	}
//	grouped := Issues.GroupByFlattenedPath(errs)
//	// Before: ZogIssueList with mixed paths
//	// After:  map[string]ZogIssueList{
//	//   "user.name":  ZogIssueList{...}, // 2 issues
//	//   "user.email": ZogIssueList{...}, // 1 issue
//	// }
func (i *issueHelpers) GroupByFlattenedPath(issues ZogIssueList) map[string]ZogIssueList {
	return p.GroupByFlattenedPath(issues)
}

// Treeify converts a ZogIssueList into a nested tree structure.
// This is useful for representing errors in a hierarchical format that mirrors
// the original data structure.
//
// Example:
//
//	errs := ZogIssueList{
//		{Path: nil, Message: "validation failed"},
//		{Path: []string{"user", "name"}, Message: "too short"},
//		{Path: []string{"users", "[0]", "email"}, Message: "invalid email"},
//	}
//	tree := Issues.Treeify(errs)
//	// Result:
//	// map[string]any{
//	//   "errors": []string{"validation failed"},
//	//   "properties": map[string]any{
//	//     "user": map[string]any{
//	//       "errors": []string{},
//	//       "name": map[string]any{"errors": []string{"too short"}},
//	//     },
//	//     "users": map[string]any{
//	//       "errors": []string{},
//	//       "items": []any{
//	//         map[string]any{
//	//           "errors": []string{},
//	//           "email": map[string]any{"errors": []string{"invalid email"}},
//	//         },
//	//       },
//	//     },
//	//   },
//	// }
func (i *issueHelpers) Treeify(issues ZogIssueList) map[string]any {
	return p.Treeify(issues)
}

// Prettify formats a ZogIssueList into a human-readable string representation.
// Each issue is displayed with a "✖" prefix, and issues with paths include
// the path information on a separate line with "→ at" prefix.
//
// Example:
//
//	errs := ZogIssueList{
//		{Path: nil, Message: `Unrecognized key: "extraKey"`},
//		{Path: []string{"username"}, Message: "Invalid input: expected string, received number"},
//		{Path: []string{"favoriteNumbers", "[1]"}, Message: "Invalid input: expected number, received string"},
//	}
//	pretty := Issues.Prettify(errs)
//	// Output:
//	// ✖ Unrecognized key: "extraKey"
//	// ✖ Invalid input: expected string, received number
//	//   → at username
//	// ✖ Invalid input: expected number, received string
//	//   → at favoriteNumbers[1]
func (i *issueHelpers) Prettify(issues ZogIssueList) string {
	return p.Prettify(issues)
}

// Collect returns issues to the pool for reuse.
// This can help make Zog more performant by reusing issue structs.
func (i *issueHelpers) Collect(issues ZogIssueList) {
	for _, iss := range issues {
		i.CollectOne(iss)
	}
}

// CollectOne returns a single issue to the pool for reuse.
func (i *issueHelpers) CollectOne(issue *ZogIssue) {
	if issue == nil {
		return
	}
	p.FreeIssue(issue)
}

// =========== DEPRECATED METHODS ===========

// Deprecated: Use Flatten instead. SanitizeList is kept for backward compatibility.
func (i *issueHelpers) SanitizeList(l ZogIssueList) []string {
	return i.Sanitize(l)
}

// Deprecated: Use FlattenAndCollect instead.
func (i issueHelpers) SanitizeListAndCollect(l ZogIssueList) []string {
	return i.SanitizeAndCollect(l)
}

// Deprecated: Use Collect instead.
func (i *issueHelpers) CollectList(issues ZogIssueList) {
	i.Collect(issues)
}

// Deprecated: Use flatten instead or write this function yourself
// Sanitize returns a slice of issue messages from a ZogIssueList.
// This is the primary sanitization method now that all schemas return ZogIssueList.
func (i *issueHelpers) Sanitize(l ZogIssueList) []string {
	errs := make([]string, len(l))
	for idx, err := range l {
		errs[idx] = err.Message
	}
	return errs
}

// Deprecated: Use FlattenAndCollect instead
// SanitizeAndCollect sanitizes the issues and returns them to the pool for reuse.
func (i issueHelpers) SanitizeAndCollect(l ZogIssueList) []string {
	errs := i.Sanitize(l)
	i.Collect(l)
	return errs
}

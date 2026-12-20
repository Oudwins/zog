package zog

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateLazySchema(t *testing.T) {
	var child *LazySchema[Node]
	EXPERIMENTAL_RECURSIVE(func(self StructSelf[Node]) *StructSchema[Node] {
		child = self()
		return Struct(nodeShape{Value: Int().Required(), Self: Ptr(child)})
	})
	node := Node{Value: 1, Self: &Node{}}
	format := WithIssueFormatter(func(i *ZogIssue, _ Ctx) { i.SetMessage("missing") })
	issues := child.Validate(&node, format)
	require.Len(t, issues, 1)
	require.Equal(t, "missing", issues[0].Message)
	require.Contains(t, Issues.Flatten(issues), "Self.Value")
	node.Self.Value = 2
	require.Empty(t, child.Validate(&node))
}

func TestValidateRecursiveUnionUpdater(t *testing.T) {
	s := recursiveUnionWithUpdater()
	leaf := &Node{Value: -1}
	node := Node{Value: 1, Self: &Node{Value: 2, Self: leaf}}
	require.Empty(t, s.Validate(&node))
	require.Contains(t, Issues.Flatten(s.Validate(leaf)), "Value")

	node.Self.Self.Value = -2
	require.Contains(t, Issues.Flatten(s.Validate(&node)), "Self.Self.Value")
}

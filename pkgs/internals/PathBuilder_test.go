package internals

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPathBuilderPushIndex(t *testing.T) {
	key := "items"
	for idx, want := range map[int]string{0: "[0]", 9: "[9]", 10: "[10]", 1234567: "[1234567]"} {
		pb := &PathBuilder{}
		pb.PushIndex(idx)
		assert.Equal(t, []string{want}, pb.ToListClone())
		assert.Equal(t, want, pb.String())

		pb.Push(&key)
		pb.PushIndex(idx)
		pb.PushIndex(idx)
		assert.Equal(t, []string{want, "items", want, want}, pb.ToListClone())
		assert.Equal(t, want+".items"+want+want, pb.String())

		pb.Pop()
		pb.Pop()
		pb.Push(&key)
		assert.Equal(t, []string{want, "items", "items"}, pb.ToListClone())
	}
}

func TestPathBuilderPushIndexDoesNotAllocate(t *testing.T) {
	pb := &PathBuilder{}
	assert.Zero(t, testing.AllocsPerRun(100, func() {
		pb.PushIndex(1234567)
		pb.Pop()
	}))
}

func TestPathBuilderEmpty(t *testing.T) {
	pb := &PathBuilder{}
	pb.Pop()
	assert.Nil(t, pb.ToListClone())
	assert.Equal(t, "", pb.String())
}

func TestPathBuilderToListCloneIsIndependent(t *testing.T) {
	key := "items"
	pb := &PathBuilder{}
	pb.Push(&key)
	pb.PushIndex(3)

	kept, modified := pb.ToListClone(), pb.ToListClone()
	modified[0], modified[1] = "changed", "changed"
	assert.Equal(t, []string{"items", "[3]"}, pb.ToListClone())

	pb.Pop()
	pb.PushIndex(4)
	assert.Equal(t, []string{"items", "[3]"}, kept)
}

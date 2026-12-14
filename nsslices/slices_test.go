package nsslices

import (
	"testing"

	assert "gotest.tools/v3/assert"
)

func TestMap(t *testing.T) {
	res := Map([]int{1, 2, 3}, func(i int) int {
		return i * 2
	})
	assert.DeepEqual(t, res, []int{2, 4, 6})
}

func TestMapEmptyNotNil(t *testing.T) {
	res := Map([]int{}, func(i int) int {
		return i * 2
	})
	assert.Assert(t, res != nil)
}

func TestFilterEmptyNotNil(t *testing.T) {
	res := Filter([]int{}, func(i int) bool {
		return i%2 == 0
	})
	assert.Assert(t, res != nil)
}

func TestFlattenEmptyNotNil(t *testing.T) {
	res := Flatten([][]int{})
	assert.Assert(t, res != nil)
}

package dsu

import (
	"testing"
)

func TestDSU(t *testing.T) {
	nodeCount := 5
	edges := [][]int{
		{0, 1},
		{1, 2},
		{2, 0},
		{3, 4}}
	components := New(nodeCount)
	for _, edge := range edges {
		components.Union(edge[0], edge[1])
	}
	if components.Count() != 2 {
		t.Errorf("incorrect number of connected components: %v != %v",
			components.Count(), 2)
	}
}

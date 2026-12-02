package main

import (
	"fmt"

	"github.com/vitsmirnov/go-dsa/segtree"
)

func main() {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}

	// simple sum segment tree
	makeLeaf := func(_ int, val int) int { return val }
	mergeSegments := func(leftSeg, rightSeg int, _, _, _ int) int { return leftSeg + rightSeg }
	segTree := segtree.New(nums, makeLeaf, mergeSegments)
	fmt.Printf("sum of %v is %v\n", nums[1:3], segTree.Query(1, 2)) // sum of [2, 3]: 5
	segTree.Update(1, 5)                                            // update nums[1] to 5
	updatedNums := segTree.Items(func(node int) int { return node })
	fmt.Printf("sum of %v is %v\n", updatedNums[1:3], segTree.Query(1, 2)) // sum of [5, 3]: 8
	fmt.Println("updated nums:", updatedNums)
	fmt.Println()

	// segment tree with min and max
	type MinMax struct{ Min, Max int }
	makeLeaf2 := func(_ int, val int) MinMax { return MinMax{Min: val, Max: val} }
	mergeSegments2 := func(leftSeg, rightSeg MinMax, _, _, _ int) MinMax {
		return MinMax{
			Min: min(leftSeg.Min, rightSeg.Min),
			Max: max(leftSeg.Max, rightSeg.Max)}
	}
	segTree2 := segtree.New(nums, makeLeaf2, mergeSegments2)
	fmt.Printf("nums range (min, max): %v\n", segTree2.Query(0, segTree.Size()-1)) // nums range: [1, 9]
	segTree2.Update(0, -10)                                                        // update nums[0] to -10
	updatedNums = segTree2.Items(func(node MinMax) int { return node.Min })
	fmt.Printf("minimum of %v is %v\n", updatedNums[0:3], segTree2.Query(0, 2).Min) // min of [-10, 2, 3]: -10
	fmt.Println("updated nums:", updatedNums)
}

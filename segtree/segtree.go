// Segment Tree data structure
package segtree

import (
	"fmt"
)

type MakeLeaf[T any, E any] func(index int, val E) T

// segments range: left segment: [left..mid], right segment: [mid+1..right]
type MergeSegments[T any] func(leftSeg, rightSeg T, left, mid, right int) T

type SegTree[T any, E any] struct {
	nodes         []T
	makeLeaf      MakeLeaf[T, E]
	mergeSegments MergeSegments[T]
	size          int
}

// New builds a new segment tree from data using makeLeaf and mergeSegments functions
func New[T any, E any](
	data []E,
	makeLeaf MakeLeaf[T, E],
	mergeSegments MergeSegments[T],
) *SegTree[T, E] {

	size := len(data)
	if size == 0 {
		panic("segtree.New: empty data slice is not allowed")
	}

	st := &SegTree[T, E]{
		nodes:         make([]T, size*4),
		makeLeaf:      makeLeaf,
		mergeSegments: mergeSegments,
		size:          size}
	st.build(data, 0, 0, size-1)
	return st
}

func (st *SegTree[T, E]) build(data []E, pos int, left, right int) {
	if left == right {
		st.nodes[pos] = st.makeLeaf(left, data[left])
		return
	}

	mid := left + (right-left)/2
	leftChild, rightChild := pos*2+1, pos*2+2
	st.build(data, leftChild, left, mid)
	st.build(data, rightChild, mid+1, right)
	st.nodes[pos] = st.mergeSegments(
		st.nodes[leftChild], st.nodes[rightChild],
		left, mid, right)
}

func (st *SegTree[T, E]) Query(left, right int) T {
	if !(0 <= left && left < st.size) || !(0 <= right && right < st.size) {
		panic(fmt.Sprintf("segtree.SegTree.Query: invalid query range: [%v..%v] "+
			"(allowed: [0..%v])", left, right, st.size-1))
	}
	if left > right {
		panic(fmt.Sprintf("segtree.SegTree.Query: query range must be positive (%v > %v)",
			left, right))
	}

	return st.query(0, 0, st.size-1, left, right)
}

func (st *SegTree[T, E]) query(pos int, segLeft, segRight, qLeft, qRight int) T {
	if segLeft == qLeft && segRight == qRight {
		return st.nodes[pos]
	}

	mid := segLeft + (segRight-segLeft)/2
	if qRight <= mid {
		return st.query(pos*2+1, segLeft, mid, qLeft, qRight)
	} else if qLeft > mid {
		return st.query(pos*2+2, mid+1, segRight, qLeft, qRight)
	} else {
		resLeft := st.query(pos*2+1, segLeft, mid, qLeft, mid)
		resRight := st.query(pos*2+2, mid+1, segRight, mid+1, qRight)
		return st.mergeSegments(resLeft, resRight, segLeft, mid, segRight)
	}
}

func (st *SegTree[T, E]) Update(index int, value E) {
	if !(0 <= index && index < st.size) {
		panic(fmt.Sprintf("segtree.SegTree.Update: index (%v) out of range [0..%v]",
			index, st.size-1))
	}

	st.update(0, 0, st.size-1, index, value)
}

func (st *SegTree[T, E]) update(pos int, left, right int, index int, value E) {
	if left == right {
		st.nodes[pos] = st.makeLeaf(left, value)
		return
	}

	mid := left + (right-left)/2
	leftChild, rightChild := pos*2+1, pos*2+2
	if index <= mid {
		st.update(leftChild, left, mid, index, value)
	} else {
		st.update(rightChild, mid+1, right, index, value)
	}
	st.nodes[pos] = st.mergeSegments(
		st.nodes[leftChild], st.nodes[rightChild],
		left, mid, right)
}

func (st *SegTree[T, E]) Size() int { return st.size }

func (st *SegTree[T, E]) Items(key func(node T) E) []E {
	res := make([]E, 0, st.size)

	var dfs func(pos, left, right int)
	dfs = func(pos, left, right int) {
		if left == right {
			res = append(res, key(st.nodes[pos]))
			return
		}

		mid := left + (right-left)/2
		dfs(pos*2+1, left, mid)
		dfs(pos*2+2, mid+1, right)
	}

	dfs(0, 0, st.size-1)
	return res
}

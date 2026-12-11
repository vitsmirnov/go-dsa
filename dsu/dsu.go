// Disjoint Set Union (Union Find) data structure
package dsu

import "fmt"

type dsuSet struct {
	parent int
	size   int
}

type DSU struct {
	sets  []dsuSet
	count int
}

func New(nodeCount int) *DSU {
	if nodeCount <= 0 {
		panic(fmt.Sprintf("dsu.New: nodeCount (%v) must be greater than 0", nodeCount))
	}

	sets := make([]dsuSet, nodeCount)
	for node := range sets {
		sets[node].parent = node
		sets[node].size = 1
	}
	return &DSU{
		sets:  sets,
		count: nodeCount}
}

func (dsu *DSU) Find(id int) int {
	size := dsu.Size()
	if !(0 <= id && id < size) {
		panic(fmt.Sprintf("dsu.DSU.Find: id (%v) out of range [0..%v]", id, size-1))
	}

	if dsu.sets[id].parent != id {
		dsu.sets[id].parent = dsu.Find(dsu.sets[id].parent)
	}
	return dsu.sets[id].parent
}

func (dsu *DSU) Union(a, b int) bool {
	size := dsu.Size()
	if !(0 <= a && a < size) {
		panic(fmt.Sprintf("dsu.DSU.Union: a (%v) out of range [0..%v]", a, size-1))
	}
	if !(0 <= b && b < size) {
		panic(fmt.Sprintf("dsu.DSU.Union: b (%v) out of range [0..%v]", b, size-1))
	}

	a, b = dsu.Find(a), dsu.Find(b)
	if a == b {
		return false
	}
	if dsu.sets[a].size < dsu.sets[b].size {
		a, b = b, a
	}
	dsu.sets[b].parent = a
	dsu.sets[a].size += dsu.sets[b].size
	dsu.count--
	return true
}

func (dsu *DSU) AreConnected(a, b int) bool {
	size := dsu.Size()
	if !(0 <= a && a < size) {
		panic(fmt.Sprintf("dsu.DSU.AreConnected: a (%v) out of range [0..%v]", a, size-1))
	}
	if !(0 <= b && b < size) {
		panic(fmt.Sprintf("dsu.DSU.AreConnected: b (%v) out of range [0..%v]", b, size-1))
	}

	return dsu.Find(a) == dsu.Find(b)
}

func (dsu *DSU) Count() int { return dsu.count }

func (dsu *DSU) Size() int { return len(dsu.sets) }

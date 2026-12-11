/*

Binary Indexed Tree / Fenwick Tree

*/

package bit

import (
	"fmt"
)

type BIT struct{ sums []int }

func New(size int) *BIT {
	if size <= 0 {
		panic(fmt.Sprintf("bit.New: size (%v) must be greater than 0", size))
	}

	return &BIT{sums: make([]int, size)}
}

func NewFromNums(nums []int) *BIT {
	size := len(nums)
	if size <= 0 {
		panic(fmt.Sprintf("bit.NewFromNums: size (%v) must be greater than 0", size))
	}

	sums := make([]int, size)
	for i, num := range nums {
		sums[i] += num
		j := i | (i + 1)
		if j < size {
			sums[j] += sums[i]
		}
	}
	return &BIT{sums: sums}
}

func (bit *BIT) Sum(left, right int) int {
	size := len(bit.sums)
	if !(0 <= left && left < size) || !(0 <= right && right < size) {
		panic(fmt.Sprintf("bit.BIT.Sum: invalid query range: [%v..%v] "+
			"(allowed: [0..%v])", left, right, size-1))
	}
	if left > right {
		panic(fmt.Sprintf("bit.BIT.Sum: query range must be positive (%v > %v)",
			left, right))
	}

	if left == 0 {
		return bit.sum(right)
	}
	return bit.sum(right) - bit.sum(left-1)
}

func (bit *BIT) sum(right int) int {
	sum := 0
	for right >= 0 {
		sum += bit.sums[right]
		right = (right & (right + 1)) - 1
	}
	return sum
}

func (bit *BIT) Update(index int, delta int) {
	size := bit.Size()
	if !(0 <= index && index < size) {
		panic(fmt.Sprintf("bit.BIT.Update: index (%v) out of range [0..%v]",
			index, size-1))
	}

	for size := len(bit.sums); index < size; index |= index + 1 {
		bit.sums[index] += delta
	}
}

func (bit *BIT) Assign(index int, value int) {
	size := bit.Size()
	if !(0 <= index && index < size) {
		panic(fmt.Sprintf("bit.BIT.Assign: index (%v) out of range [0..%v]",
			index, size-1))
	}

	delta := value - bit.Item(index)
	bit.Update(index, delta)
}

func (bit *BIT) Item(index int) int {
	size := bit.Size()
	if !(0 <= index && index < size) {
		panic(fmt.Sprintf("bit.BIT.Item: index (%v) out of range [0..%v]",
			index, size-1))
	}

	return bit.Sum(index, index)
}

func (bit *BIT) Size() int { return len(bit.sums) }

func (bit BIT) String() string {
	if bit.Size() == 0 {
		return "[]"
	}

	res := make([]byte, 0, len(bit.sums)*2+2)
	res = append(res, '[')
	for i := range bit.sums {
		res = fmt.Appendf(res, "%v ", bit.Item(i))
	}
	res[len(res)-1] = ']'
	return string(res)
}

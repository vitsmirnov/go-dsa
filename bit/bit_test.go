package bit

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestBIT(t *testing.T) {
	const loopCount = 10_000
	const numsLen int = 1e5
	const numRange int = 1e5
	const numDelta int = 100

	nums := make([]int, numsLen)
	for i := range nums {
		nums[i] = rand.IntN(numRange*2+1) - numRange
	}
	bit := NewFromNums(nums)
	for i, num := range nums {
		if bit.Item(i) != num {
			t.Errorf("bit.Item(%v): %v != %v", i, bit.Item(i), num)
		}
	}

	for range loopCount {
		right := rand.IntN(numsLen)
		left := rand.IntN(right + 1)
		if bit.Sum(left, right) != sum(nums, left, right) {
			t.Errorf("bit.Sum(%v, %v) is not correct", left, right)
		}

		index := rand.IntN(numsLen)
		delta := rand.IntN(numDelta*2+1) - numDelta
		bit.Update(index, delta)
		nums[index] += delta
		if bit.Item(index) != nums[index] {
			t.Errorf("bit.Item(%v, %v) is not correct after being updated", left, right)
		}

		newNum := rand.IntN(numRange*2+1) - numRange
		bit.Assign(index, newNum)
		nums[index] = newNum
		if bit.Item(index) != nums[index] {
			t.Errorf("bit.Item(%v, %v) is not correct after being updated", left, right)
		}

		left, right = max(index-1, 0), min(index+1, numsLen-1)
		if bit.Sum(left, right) != sum(nums, left, right) {
			t.Errorf("bit.Sum(%v, %v) is not correct after being updated", left, right)
		}
	}
}

func TestBITString(t *testing.T) {
	nums := []int{1, 2, 3}
	bit := NewFromNums(nums)
	numsS := fmt.Sprint(nums)
	bitS := fmt.Sprint(bit)
	if numsS != bitS {
		t.Errorf("bit.String() failed: \"%v\" != \"%v\"", numsS, bitS)
	}
}

func sum(nums []int, left, right int) int {
	sum := 0
	for ; left <= right; left++ {
		sum += nums[left]
	}
	return sum
}

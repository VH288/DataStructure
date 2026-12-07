package main

import "fmt"

func sortWithTrace(nums, buffer []int, lo, hi int) {
	if hi-lo <= 1 {
		return
	}

	mid := lo + (hi-lo)/2
	fmt.Printf("bagi: %v -> %v | %v\n", nums[lo:hi], nums[lo:mid], nums[mid:hi])
	sortWithTrace(nums, buffer, lo, mid)
	sortWithTrace(nums, buffer, mid, hi)

	i, j := lo, mid
	for k := lo; k < hi; k++ {
		if i < mid && (j == hi || nums[i] <= nums[j]) {
			buffer[k] = nums[i]
			i++
		} else {
			buffer[k] = nums[j]
			j++
		}
	}
	fmt.Printf("gabung: %v + %v -> %v\n", nums[lo:mid], nums[mid:hi], buffer[lo:hi])
	copy(nums[lo:hi], buffer[lo:hi])
}

func main() {
	nums := []int{8, 3, 2, 9, 7}
	buffer := make([]int, len(nums))
	sortWithTrace(nums, buffer, 0, len(nums))
	fmt.Println("hasil:", nums)
}

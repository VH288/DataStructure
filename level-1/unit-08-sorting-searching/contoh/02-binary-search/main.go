package main

import "fmt"

// findAny returns an index with the target value, not necessarily the first.
func findAny(nums []int, target int) int {
	left, right := 0, len(nums)-1
	for left <= right {
		mid := left + (right-left)/2
		switch value := nums[mid]; {
		case value < target:
			left = mid + 1
		case value > target:
			right = mid - 1
		default:
			return mid
		}
	}
	return -1
}

func main() {
	nums := []int{1, 3, 5, 7}
	fmt.Println("target 5:", findAny(nums, 5))
	fmt.Println("target 4:", findAny(nums, 4))
}

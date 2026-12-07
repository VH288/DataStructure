package main

import "fmt"

func sumFrom(nums []int, i int) int {
	if i == len(nums) {
		return 0
	}
	return nums[i] + sumFrom(nums, i+1)
}

func main() {
	fmt.Println(sumFrom([]int{2, 3, 4}, 0))
}

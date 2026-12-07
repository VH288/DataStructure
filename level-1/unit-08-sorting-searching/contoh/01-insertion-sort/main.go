package main

import "fmt"

func main() {
	nums := []int{5, 2, 4, 1}
	for i := 1; i < len(nums); i++ {
		value, j := nums[i], i
		for j > 0 && nums[j-1] > value {
			nums[j] = nums[j-1]
			j--
		}
		nums[j] = value
	}
	fmt.Println(nums)
}

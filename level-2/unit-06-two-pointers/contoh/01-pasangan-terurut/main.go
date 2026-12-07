// Materi: ../../README.md
package main

import "fmt"

func main() {
	nums := []int{1, 2, 4, 6, 9}
	target := 10
	left, right := 0, len(nums)-1

	for left < right {
		sum := nums[left] + nums[right]
		switch {
		case sum == target:
			fmt.Println(nums[left], nums[right])
			return
		case sum < target:
			left++
		default:
			right--
		}
	}
}

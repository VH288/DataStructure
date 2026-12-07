package main

import "fmt"

func main() {
	nums := []int{1, 1, 2, 2, 3}
	k := RemoveDuplicates(nums)
	fmt.Println(k, nums[:k])
}

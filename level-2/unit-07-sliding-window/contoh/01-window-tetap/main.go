package main

import "fmt"

func main() {
	nums := []int{2, 1, 5, 1, 3}
	const k = 3

	sum := 0
	for _, value := range nums[:k] {
		sum += value
	}
	best := sum
	fmt.Println("jumlah window:", sum)

	for right := k; right < len(nums); right++ {
		sum += nums[right] - nums[right-k]
		best = max(best, sum)
		fmt.Println("jumlah window:", sum)
	}
	fmt.Println("maksimum:", best)
}

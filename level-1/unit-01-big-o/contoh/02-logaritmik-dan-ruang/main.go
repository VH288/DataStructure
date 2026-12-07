// Penjelasan dan peta belajar: ../../README.md.
package main

import "fmt"

func jumlah(nums []int) int {
	total := 0
	for _, nilai := range nums {
		total += nilai
	}
	return total
}

func main() {
	sisa, langkah := 16, 0
	for sisa > 1 {
		sisa /= 2
		langkah++
	}
	fmt.Println("langkah:", langkah)

	nums := []int{2, 4, 6}
	fmt.Println("jumlah tanpa salinan:", jumlah(nums))

	salinan := make([]int, len(nums))
	copy(salinan, nums)
	fmt.Println("jumlah dengan salinan:", jumlah(salinan))
}

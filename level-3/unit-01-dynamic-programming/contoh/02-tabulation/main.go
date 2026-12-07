package main

import "fmt"

func main() {
	biaya := []int{10, 15, 20}
	// tiba[i] adalah biaya minimum saat tiba, sebelum membayar anak tangga i.
	tiba := make([]int, len(biaya)+1)
	for i := 2; i < len(tiba); i++ {
		tiba[i] = min(tiba[i-1]+biaya[i-1], tiba[i-2]+biaya[i-2])
	}
	fmt.Println(tiba[len(biaya)])
}

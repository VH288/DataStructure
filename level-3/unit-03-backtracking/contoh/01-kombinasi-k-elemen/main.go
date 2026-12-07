package main

import (
	"fmt"
	"slices"
)

func main() {
	const n, k = 4, 2
	pilihan := make([]int, 0, k)
	var hasil [][]int
	var jelajahi func(int)
	jelajahi = func(awal int) {
		sisa := k - len(pilihan)
		if sisa == 0 {
			hasil = append(hasil, slices.Clone(pilihan))
			return
		}
		for nilai := awal; nilai <= n-sisa+1; nilai++ {
			pilihan = append(pilihan, nilai)
			jelajahi(nilai + 1)
			pilihan = pilihan[:len(pilihan)-1]
		}
	}
	jelajahi(1)
	fmt.Println(hasil)
}

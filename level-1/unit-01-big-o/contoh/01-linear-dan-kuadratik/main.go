// Penjelasan dan peta belajar: ../../README.md.
package main

import "fmt"

func main() {
	nums := []int{2, 4, 6}
	jumlah, kunjungan := 0, 0
	for _, nilai := range nums {
		jumlah += nilai
		kunjungan++
	}

	pasangan := 0
	for range nums {
		for range nums {
			pasangan++
		}
	}

	fmt.Println("jumlah:", jumlah)
	fmt.Println("kunjungan linear:", kunjungan)
	fmt.Println("pasangan berurutan:", pasangan)
}

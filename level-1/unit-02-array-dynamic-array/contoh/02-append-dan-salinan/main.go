package main

import "fmt"

func main() {
	asli := make([]int, 2, 2)
	asli[0], asli[1] = 10, 20
	fmt.Println("kapasitas awal:", cap(asli))

	asli = append(asli, 30)
	fmt.Println("panjang setelah append:", len(asli))

	salinan := make([]int, len(asli))
	copy(salinan, asli)
	salinan[0] = 99
	fmt.Println("asli:", asli)
	fmt.Println("salinan:", salinan)
}

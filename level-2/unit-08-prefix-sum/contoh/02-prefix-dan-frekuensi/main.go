package main

import "fmt"

func main() {
	// Prefix sebelum posisi akhir pada [2, -2, 3, -3].
	previous := []int{0, 2, 0, 3}
	freq := make(map[int]int)
	for _, prefix := range previous {
		freq[prefix]++
	}

	current, target := 0, 0
	fmt.Println("awal subarray yang cocok:", freq[current-target])
	freq[current]++
	fmt.Println("frekuensi prefix 0 setelah dicatat:", freq[current])
}

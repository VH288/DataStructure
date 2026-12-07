package main

import "fmt"

func main() {
	runes := []rune("abcabcbb")
	freq := make(map[rune]int)
	left, best := 0, 0

	for right, incoming := range runes {
		freq[incoming]++
		fmt.Printf("kanan=%d masuk=%c frekuensi=%d -> ", right, incoming, freq[incoming])

		for freq[incoming] > 1 {
			outgoing := runes[left]
			freq[outgoing]--
			if freq[outgoing] == 0 {
				delete(freq, outgoing)
			}
			left++
		}

		length := right - left + 1
		best = max(best, length)
		fmt.Printf("kiri=%d panjang=%d\n", left, length)
	}
	fmt.Println("panjang maksimum:", best)
}

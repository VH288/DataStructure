package main

import "fmt"

func main() {
	need := make(map[rune]int)
	for _, r := range "AAB" {
		need[r]++
	}

	window := []rune("ABA")
	freq := make(map[rune]int)
	met := 0
	for _, r := range window {
		freq[r]++
		if freq[r] == need[r] {
			met++
		}
	}
	fmt.Printf("%s: %t\n", string(window), met == len(need))

	outgoing := window[0]
	if freq[outgoing] == need[outgoing] {
		met--
	}
	freq[outgoing]--
	window = window[1:]
	fmt.Printf("%s: %t\n", string(window), met == len(need))
}

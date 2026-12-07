package main

import "fmt"

func main() {
	frekuensi := make(map[rune]int)
	for _, r := range "banana" {
		frekuensi[r]++
	}

	for _, r := range "abn" {
		fmt.Printf("%c: %d\n", r, frekuensi[r])
	}
}

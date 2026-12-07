package main

import "fmt"

// expand hanya memeriksa satu pusat yang diberikan.
func expand(rs []rune, left, right int) string {
	for left >= 0 && right < len(rs) && rs[left] == rs[right] {
		left--
		right++
	}
	return string(rs[left+1 : right])
}

func main() {
	fmt.Println("ganjil:", expand([]rune("a😊a"), 1, 1))
	fmt.Println("genap:", expand([]rune("b😊😊c"), 1, 2))
}

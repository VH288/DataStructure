// Materi: ../../README.md
package main

import "fmt"

func isPalindrome(s string) bool {
	runes := []rune(s)
	left, right := 0, len(runes)-1
	for left < right {
		if runes[left] != runes[right] {
			return false
		}
		left++
		right--
	}
	return true
}

func main() {
	for _, s := range []string{"katak", "Go"} {
		fmt.Println(s, isPalindrome(s))
	}
}

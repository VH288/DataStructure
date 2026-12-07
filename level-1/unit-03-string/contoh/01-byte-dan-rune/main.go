package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "Go😊"
	fmt.Println("byte:", len(s))
	fmt.Println("rune:", utf8.RuneCountInString(s))
	for i, r := range s {
		fmt.Printf("%d: %c\n", i, r)
	}
}

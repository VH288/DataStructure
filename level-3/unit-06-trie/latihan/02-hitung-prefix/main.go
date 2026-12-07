package main

import "fmt"

func main() {
	words := []string{"go", "golang", "gone", "java"}
	fmt.Println(CountWithPrefix(words, "go"))
}

package main

import "fmt"

func main() {
	trie := NewTrie()
	trie.Insert("go")
	trie.Insert("golang")
	fmt.Println(trie.Search("go"))
	fmt.Println(trie.Search("gol"))
	fmt.Println(trie.StartsWith("gol"))
}

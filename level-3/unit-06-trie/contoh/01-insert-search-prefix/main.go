package main

import "fmt"

type node struct {
	children map[rune]*node
	terminal bool
}

func (n *node) insert(word string) {
	for _, ch := range word {
		next := n.children[ch]
		if next == nil {
			if n.children == nil {
				n.children = make(map[rune]*node)
			}
			next = &node{}
			n.children[ch] = next
		}
		n = next
	}
	n.terminal = true
}

func (n *node) follow(prefix string) *node {
	for _, ch := range prefix {
		n = n.children[ch]
		if n == nil {
			return nil
		}
	}
	return n
}

func main() {
	var root node
	root.insert("go")
	root.insert("golang")

	for _, word := range []string{"go", "gol"} {
		end := root.follow(word)
		fmt.Printf("search %q: %t\n", word, end != nil && end.terminal)
	}
	fmt.Printf("startsWith %q: %t\n", "gol", root.follow("gol") != nil)
}

package main

import (
	"encoding/json"
	"os"
	"slices"
)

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

func (n *node) collect(path []rune, words *[]string) {
	if n.terminal {
		*words = append(*words, string(path))
	}

	keys := make([]rune, 0, len(n.children))
	for ch := range n.children {
		keys = append(keys, ch)
	}
	slices.Sort(keys)
	for _, ch := range keys {
		n.children[ch].collect(append(path, ch), words)
	}
}

func (n *node) autocomplete(prefix string) []string {
	for _, ch := range prefix {
		n = n.children[ch]
		if n == nil {
			return []string{}
		}
	}

	words := []string{}
	n.collect([]rune(prefix), &words)
	return words
}

func main() {
	var root node
	for _, word := range []string{"go", "golang", "gone", "java"} {
		root.insert(word)
	}

	if err := json.NewEncoder(os.Stdout).Encode(root.autocomplete("go")); err != nil {
		panic(err)
	}
}

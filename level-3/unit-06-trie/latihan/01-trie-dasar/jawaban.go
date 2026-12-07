package main

type Trie struct {
	children map[rune]*Trie
	terminal bool
}

// NewTrie membuat trie kosong yang siap dipakai.
// Waktu:
// Ruang:
func NewTrie() *Trie {
	panic("belum dikerjakan")
}

// Insert menyimpan kata secara utuh; kata kosong sah dan duplikat tidak mengubah hasil pencarian.
// Waktu:
// Ruang:
func (t *Trie) Insert(word string) {
	panic("belum dikerjakan")
}

// Search memeriksa apakah kata utuh pernah dimasukkan.
// Waktu:
// Ruang:
func (t *Trie) Search(word string) bool {
	panic("belum dikerjakan")
}

// StartsWith memeriksa keberadaan jalur awalan; awalan kosong selalu ada.
// Waktu:
// Ruang:
func (t *Trie) StartsWith(prefix string) bool {
	panic("belum dikerjakan")
}

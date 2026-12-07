package main

import "testing"

func runCase(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("jawaban panic: %v", r)
		}
	}()
	fn()
}

func assertEqual[T comparable](t *testing.T, operation, input string, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("%s(%q) = %v, ingin %v", operation, input, got, want)
	}
}

func TestTrie(t *testing.T) {
	tests := []struct {
		name string
		run  func(*testing.T, *Trie)
	}{
		{"kata utuh dan awalan", func(t *testing.T, trie *Trie) {
			trie.Insert("go")
			trie.Insert("golang")
			assertEqual(t, "Search", "go", trie.Search("go"), true)
			assertEqual(t, "Search", "gol", trie.Search("gol"), false)
			assertEqual(t, "StartsWith", "gol", trie.StartsWith("gol"), true)
			assertEqual(t, "Search", "golang", trie.Search("golang"), true)
			assertEqual(t, "StartsWith", "golang", trie.StartsWith("golang"), true)
			assertEqual(t, "StartsWith", "gone", trie.StartsWith("gone"), false)
		}},
		{"root sebelum dan sesudah kata kosong", func(t *testing.T, trie *Trie) {
			assertEqual(t, "Search", "", trie.Search(""), false)
			assertEqual(t, "StartsWith", "", trie.StartsWith(""), true)
			assertEqual(t, "StartsWith", "g", trie.StartsWith("g"), false)
			trie.Insert("go")
			assertEqual(t, "Search", "", trie.Search(""), false)
			trie.Insert("")
			assertEqual(t, "Search", "", trie.Search(""), true)
			assertEqual(t, "StartsWith", "", trie.StartsWith(""), true)
			assertEqual(t, "Search", "go", trie.Search("go"), true)
		}},
		{"duplikat dan cabang berbagi awalan", func(t *testing.T, trie *Trie) {
			trie.Insert("gone")
			trie.Insert("go")
			trie.Insert("golang")
			trie.Insert("gone")
			assertEqual(t, "Search", "gone", trie.Search("gone"), true)
			assertEqual(t, "Search", "go", trie.Search("go"), true)
			assertEqual(t, "Search", "golang", trie.Search("golang"), true)
			assertEqual(t, "Search", "gon", trie.Search("gon"), false)
		}},
		{"Unicode dan pencocokan persis", func(t *testing.T, trie *Trie) {
			trie.Insert("😊猫")
			trie.Insert("café")
			assertEqual(t, "Search", "😊猫", trie.Search("😊猫"), true)
			assertEqual(t, "Search", "😊", trie.Search("😊"), false)
			assertEqual(t, "StartsWith", "😊", trie.StartsWith("😊"), true)
			assertEqual(t, "StartsWith", "😊狗", trie.StartsWith("😊狗"), false)
			assertEqual(t, "Search", "cafe\u0301", trie.Search("cafe\u0301"), false)
			assertEqual(t, "StartsWith", "Caf", trie.StartsWith("Caf"), false)
		}},
		{"dua trie independen", func(t *testing.T, trie *Trie) {
			trie.Insert("go")
			other := NewTrie()
			other.Insert("java")
			assertEqual(t, "Search", "go", trie.Search("go"), true)
			assertEqual(t, "Search", "go", other.Search("go"), false)
			assertEqual(t, "StartsWith", "ja", trie.StartsWith("ja"), false)
			assertEqual(t, "Search", "java", other.Search("java"), true)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() { tt.run(t, NewTrie()) })
		})
	}
}

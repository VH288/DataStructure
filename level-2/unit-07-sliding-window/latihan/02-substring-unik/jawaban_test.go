package main

import "testing"

func TestLongestUniqueLength(t *testing.T) {
	cases := []struct {
		name string
		s    string
		want int
	}{
		{"pengulangan ASCII", "abcabcbb", 3},
		{"pengulangan emoji dihitung sebagai rune", "😊a😊b", 3},
		{"string kosong", "", 0},
		{"semua rune sama", "aaaa", 1},
		{"kemunculan lama di luar jendela", "abba", 2},
		{"hasil harus kontigu", "abacada", 3},
		{"peka huruf besar kecil", "aA", 2},
		{"tanpa normalisasi Unicode", "e\u0301é", 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, LongestUniqueLength(tc.s), tc.want)
			})
		})
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("hasil = %v, ingin %v", got, want)
	}
}

func runCase(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("jawaban panic: %v", r)
		}
	}()
	fn()
}

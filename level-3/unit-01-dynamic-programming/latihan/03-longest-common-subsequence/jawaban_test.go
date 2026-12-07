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

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("hasil = %v, ingin %v", got, want)
	}
}

func TestLCSLength(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want int
	}{
		{"contoh dengan celah", "abcde", "ace", 3},
		{"rune multibyte", "😊a界", "😊界", 2},
		{"rune berulang", "aab", "aba", 2},
		{"jumlah kemunculan terbatas", "aaaa", "aa", 2},
		{"urutan berbeda", "abc", "cba", 1},
		{"tidak cocok", "abc", "XYZ", 0},
		{"keduanya kosong", "", "", 0},
		{"kiri kosong", "", "abc", 0},
		{"kanan kosong", "abc", "", 0},
		{"case sensitive", "aA", "AA", 1},
		{"tanpa normalisasi unicode", "é", "e\u0301", 0},
		{"rune penggabung", "e\u0301", "\u0301", 1},
		{"panjang berbeda kiri", "z", "abcdez", 1},
		{"panjang berbeda kanan", "abcdez", "z", 1},
		{"pilihan bukan greedy", "abcbdab", "bdcaba", 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, LCSLength(tt.a, tt.b), tt.want)
			})
		})
	}
}

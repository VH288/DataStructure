package main

import "testing"

func TestMinWindow(t *testing.T) {
	cases := []struct {
		name   string
		s      string
		target string
		want   string
	}{
		{"minimum sesudah beberapa kandidat", "ADOBECODEBANC", "ABC", "BANC"},
		{"frekuensi target dan rune berlebih", "aaab", "aab", "aab"},
		{"seri memilih awal paling kiri", "baxab", "ab", "ba"},
		{"target kosong", "abc", "", ""},
		{"sumber kosong", "", "a", ""},
		{"rune target ada tetapi kurang", "ab", "aa", ""},
		{"peka huruf besar kecil", "abc", "ABC", ""},
		{"jendela Unicode", "😊a界😊", "界😊", "界😊"},
		{"seri rune bukan seri byte", "a😊bxxacb", "ab", "a😊b"},
		{"tanpa normalisasi Unicode", "e\u0301", "é", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, MinWindow(tc.s, tc.target), tc.want)
			})
		})
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("hasil = <%v>, ingin <%v>", got, want)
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

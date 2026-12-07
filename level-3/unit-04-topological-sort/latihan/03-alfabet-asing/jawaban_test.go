package main

import (
	"slices"
	"testing"
)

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

func TestAlienOrder(t *testing.T) {
	type result struct {
		order string
		ok    bool
	}
	tests := []struct {
		name  string
		words []string
		want  result
	}{
		{"contoh", []string{"wrt", "wrf", "er", "ett", "rftt"}, result{"wertf", true}},
		{"prefix terbalik", []string{"abc", "ab"}, result{"", false}},
		{"prefix pendek dahulu", []string{"ab", "abc"}, result{"abc", true}},
		{"siklus", []string{"z", "x", "z"}, result{"", false}},
		{"siklus dengan rune terisolasi", []string{"za", "zb", "za"}, result{"", false}},
		{"daftar nil", nil, result{"", true}},
		{"kata kosong adalah prefix sah", []string{"", "ba"}, result{"ab", true}},
		{"kata identik", []string{"ab", "ab"}, result{"ab", true}},
		{"Unicode dan rune terisolasi", []string{"😊a", "😊b"}, result{"ab😊", true}},
		{"constraint berulang", []string{"za", "zb", "ca", "cb"}, result{"abzc", true}},
		{"abaikan perbedaan setelah yang pertama", []string{"zb", "ya"}, result{"abzy", true}},
		{"tanpa normalisasi Unicode", []string{"é", "e\u0301"}, result{"ée\u0301", true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.words)
				order, ok := AlienOrder(tt.words)
				assertEqual(t, result{order, ok}, tt.want)
				if !slices.Equal(tt.words, before) {
					t.Errorf("words berubah: %v, semula %v", tt.words, before)
				}
			})
		})
	}
}

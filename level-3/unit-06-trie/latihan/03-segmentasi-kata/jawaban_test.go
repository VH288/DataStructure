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
		t.Fatalf("hasil = %v, ingin %v", got, want)
	}
}

func TestCanSegment(t *testing.T) {
	tests := []struct {
		name       string
		text       string
		dictionary []string
		want       bool
	}{
		{"contoh berhasil", "leetcode", []string{"leet", "code"}, true},
		{"contoh gagal", "catsandog", []string{"cats", "dog", "sand", "and", "cat"}, false},
		{"terpanjang dahulu gagal", "aaaaab", []string{"aaaa", "aaa", "aab"}, true},
		{"awalan bukan kata utuh", "go", []string{"golang"}, false},
		{"teks kosong dengan kamus", "", []string{"go"}, true},
		{"teks dan kamus kosong", "", nil, true},
		{"teks tidak kosong tanpa kamus", "a", []string{}, false},
		{"Unicode dan kata dipakai ulang", "你好你好", []string{"你好"}, true},
		{"duplikat dan penggunaan ulang", "gogogo", []string{"go", "go"}, true},
		{"lewati terminal untuk kata yang lebih panjang", "gopher", []string{"go", "gopher"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.dictionary)
				assertEqual(t, CanSegment(tt.text, tt.dictionary), tt.want)
				if !slices.Equal(tt.dictionary, before) {
					t.Errorf("dictionary berubah: %q, semula %q", tt.dictionary, before)
				}
			})
		})
	}
}

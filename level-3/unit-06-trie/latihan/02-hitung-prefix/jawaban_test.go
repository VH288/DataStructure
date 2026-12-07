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

func TestCountWithPrefix(t *testing.T) {
	tests := []struct {
		name   string
		words  []string
		prefix string
		want   int
	}{
		{"contoh", []string{"go", "golang", "gone", "java"}, "go", 3},
		{"duplikat kata dan cabang lebih panjang", []string{"gone", "go", "go", "gon", "gone"}, "gon", 3},
		{"awalan kosong menghitung kata kosong", []string{"", "go", ""}, "", 3},
		{"daftar nil", nil, "go", 0},
		{"daftar dan awalan kosong", []string{}, "", 0},
		{"Unicode", []string{"😊a", "😊猫", "猫", "😊"}, "😊", 3},
		{"jalur putus", []string{"golang", "go", "golf"}, "golfy", 0},
		{"peka huruf besar-kecil", []string{"go", "Go", "Goose"}, "go", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.words)
				assertEqual(t, CountWithPrefix(tt.words, tt.prefix), tt.want)
				if !slices.Equal(tt.words, before) {
					t.Errorf("words berubah: %q, semula %q", tt.words, before)
				}
			})
		})
	}
}

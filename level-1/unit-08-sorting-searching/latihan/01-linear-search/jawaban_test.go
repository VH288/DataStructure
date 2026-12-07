package main

import (
	"slices"
	"testing"
)

func TestLinearSearch(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{"contoh duplikat", []int{4, 2, 4}, 4, 0},
		{"beberapa duplikat di tengah", []int{7, 3, 3, 3, 8, 3}, 3, 1},
		{"negatif", []int{2, -5, 0, -5}, -5, 1},
		{"terakhir", []int{4, 2, 9}, 9, 2},
		{"kosong", []int{}, 1, -1},
		{"nil", nil, 1, -1},
		{"tidak ada di bawah", []int{2, 4, 6}, 1, -1},
		{"tidak ada di atas", []int{2, 4, 6}, 7, -1},
		{"tidak ada di tengah", []int{2, 4, 6}, 3, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.nums)
				got := LinearSearch(tt.nums, tt.target)
				assertEqual(t, got, tt.want)
				if !slices.Equal(tt.nums, before) {
					t.Fatalf("input berubah: %v, semula %v", tt.nums, before)
				}
			})
		})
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

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("hasil = %v, ingin %v", got, want)
	}
}

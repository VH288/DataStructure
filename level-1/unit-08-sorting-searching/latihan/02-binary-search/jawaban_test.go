package main

import (
	"slices"
	"testing"
)

func TestBinarySearch(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{"contoh duplikat", []int{1, 2, 2, 4}, 2, 1},
		{"banyak duplikat di tengah", []int{1, 2, 2, 2, 2, 2, 4}, 2, 1},
		{"duplikat di awal", []int{1, 1, 1, 2, 3}, 1, 0},
		{"duplikat di akhir", []int{1, 2, 3, 3, 3}, 3, 2},
		{"semua sama", []int{5, 5, 5, 5}, 5, 0},
		{"elemen pertama", []int{1, 2, 3, 4}, 1, 0},
		{"elemen terakhir", []int{1, 2, 3, 4}, 4, 3},
		{"negatif", []int{-5, -3, -3, 0}, -3, 1},
		{"satu elemen cocok", []int{4}, 4, 0},
		{"kosong", []int{}, 2, -1},
		{"nil", nil, 2, -1},
		{"tidak ada di bawah", []int{1, 2, 2, 4}, 0, -1},
		{"tidak ada di atas", []int{1, 2, 2, 4}, 5, -1},
		{"tidak ada di tengah", []int{1, 2, 2, 4}, 3, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.nums)
				got := BinarySearch(tt.nums, tt.target)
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

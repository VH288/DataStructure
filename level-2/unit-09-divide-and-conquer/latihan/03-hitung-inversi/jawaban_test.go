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

func TestCountInversions(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int64
	}{
		{"contoh", []int{2, 4, 1, 3, 5}, 3},
		{"terbalik", []int{3, 2, 1}, 3},
		{"semua setara", []int{2, 2, 2}, 0},
		{"inversi silang dengan duplikat", []int{2, 2, 1, 1}, 4},
		{"negatif dan duplikat", []int{-1, -3, -3, 0, -2}, 4},
		{"sudah terurut", []int{-2, 0, 1, 3}, 0},
		{"satu elemen", []int{1}, 0},
		{"nil", nil, 0},
		{"slice kosong", []int{}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.nums)
				assertEqual(t, CountInversions(tt.nums), tt.want)
				if !slices.Equal(tt.nums, before) {
					t.Errorf("input berubah: %v, semula %v", tt.nums, before)
				}
			})
		})
	}
}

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

func TestMinJumps(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"contoh", []int{2, 3, 1, 1, 4}, 2},
		{"stagnasi sebelum tujuan", []int{3, 2, 1, 0, 4}, -1},
		{"nil", nil, 0},
		{"kosong", []int{}, 0},
		{"satu elemen", []int{0}, 0},
		{"tidak bisa mulai", []int{0, 1}, -1},
		{"jangkauan melewati ujung", []int{5, 0, 0}, 1},
		{"mendarat terjauh membuat buntu", []int{2, 3, 0, 1, 4}, 2},
		{"batas membaik beberapa kali dalam satu lapisan", []int{3, 3, 3, 3, 1, 1, 1}, 2},
		{"tiga lompatan", []int{1, 2, 1, 1, 1}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.nums)
				got := MinJumps(tt.nums)
				assertEqual(t, got, tt.want)
				if !slices.Equal(tt.nums, before) {
					t.Errorf("nums berubah: %v, semula %v", tt.nums, before)
				}
			})
		})
	}
}

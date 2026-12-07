package main

import (
	"slices"
	"testing"
)

func TestKthLargest(t *testing.T) {
	type result struct {
		value int
		ok    bool
	}
	tests := []struct {
		name string
		nums []int
		k    int
		want result
	}{
		{name: "contoh", nums: []int{3, 2, 1, 5, 6, 4}, k: 2, want: result{5, true}},
		{name: "duplikat tetap dihitung", nums: []int{3, 5, 5, 2}, k: 2, want: result{5, true}},
		{name: "maksimum nol", nums: []int{-4, 0, -2}, k: 1, want: result{0, true}},
		{name: "k sama dengan panjang", nums: []int{-3, -1, -2}, k: 3, want: result{-3, true}},
		{name: "k nol", nums: []int{1, 2}, k: 0},
		{name: "k negatif", nums: []int{1, 2}, k: -1},
		{name: "k melebihi panjang", nums: []int{1, 2}, k: 3},
		{name: "input nil", k: 1},
		{name: "slice kosong", nums: []int{}, k: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.nums)
				value, ok := KthLargest(tt.nums, tt.k)
				assertEqual(t, result{value, ok}, tt.want)
				if !slices.Equal(tt.nums, before) {
					t.Fatalf("nums berubah: hasil %v, semula %v", tt.nums, before)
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

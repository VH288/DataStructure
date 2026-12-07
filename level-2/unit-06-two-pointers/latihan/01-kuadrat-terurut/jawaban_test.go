package main

import (
	"slices"
	"testing"
)

func TestSortedSquares(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want []int
	}{
		{"negatif nol dan positif", []int{-4, -1, 0, 3, 10}, []int{0, 1, 9, 16, 100}},
		{"semua negatif dengan duplikat", []int{-3, -2, -2}, []int{4, 4, 9}},
		{"kuadrat sama dari kedua ujung", []int{-2, 0, 2}, []int{0, 4, 4}},
		{"satu elemen di batas nilai", []int{-1000}, []int{1000000}},
		{"slice kosong", []int{}, nil},
		{"slice nil", nil, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tc.nums)
				if got := SortedSquares(tc.nums); !slices.Equal(got, tc.want) {
					t.Fatalf("hasil = %v, ingin %v", got, tc.want)
				}
				if !slices.Equal(tc.nums, before) {
					t.Fatalf("input berubah: %v, semula %v", tc.nums, before)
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

package main

import (
	"slices"
	"testing"
)

func TestRangeSums(t *testing.T) {
	cases := []struct {
		name    string
		nums    []int
		queries [][2]int
		want    []int
	}{
		{"contoh", []int{2, 4, 1, 3}, [][2]int{{1, 3}, {0, 0}}, []int{8, 2}},
		{"seluruh range", []int{2, 4, 1, 3}, [][2]int{{0, 3}}, []int{10}},
		{"negatif dan duplikat", []int{-3, 2, -5, 4}, [][2]int{{0, 2}, {2, 3}, {0, 2}}, []int{-6, -1, -6}},
		{"satu elemen", []int{-7}, [][2]int{{0, 0}}, []int{-7}},
		{"queries kosong", []int{1, 2}, [][2]int{}, []int{}},
		{"nums kosong dan queries kosong", []int{}, [][2]int{}, []int{}},
		{"keduanya nil", nil, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				beforeNums := slices.Clone(tc.nums)
				beforeQueries := slices.Clone(tc.queries)
				got := RangeSums(tc.nums, tc.queries)
				if !slices.Equal(got, tc.want) {
					t.Fatalf("hasil = %v, ingin %v", got, tc.want)
				}
				if !slices.Equal(tc.nums, beforeNums) {
					t.Fatalf("nums berubah: %v, semula %v", tc.nums, beforeNums)
				}
				if !slices.Equal(tc.queries, beforeQueries) {
					t.Fatalf("queries berubah: %v, semula %v", tc.queries, beforeQueries)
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

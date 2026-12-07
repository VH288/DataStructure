package main

import (
	"slices"
	"testing"
)

func TestThreeSum(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want [][]int
	}{
		{"dua triplet dan input tidak terurut", []int{-1, 0, 1, 2, -1, -4}, [][]int{{-1, -1, 2}, {-1, 0, 1}}},
		{"beberapa pasangan untuk nilai awal yang sama", []int{-3, 3, 0, 2, -2, 1, -1, 2, -2}, [][]int{{-3, 0, 3}, {-3, 1, 2}, {-2, -1, 3}, {-2, 0, 2}, {-1, 0, 1}}},
		{"empat nol hanya satu triplet", []int{0, 0, 0, 0}, [][]int{{0, 0, 0}}},
		{"pasangan nilai sama dari indeks berbeda", []int{1, -2, 1}, [][]int{{-2, 1, 1}}},
		{"satu indeks tidak boleh dipakai dua kali", []int{1, -2, 4}, nil},
		{"tanpa solusi", []int{3, 1, 2}, nil},
		{"kurang dari tiga elemen", []int{0, 0}, nil},
		{"slice kosong", []int{}, nil},
		{"slice nil", nil, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tc.nums)
				got := ThreeSum(tc.nums)
				if !slices.EqualFunc(got, tc.want, slices.Equal[[]int]) {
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

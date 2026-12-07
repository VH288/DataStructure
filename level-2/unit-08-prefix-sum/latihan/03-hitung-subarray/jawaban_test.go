package main

import (
	"slices"
	"testing"
)

func TestCountSubarraysSum(t *testing.T) {
	cases := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{"contoh berulang", []int{1, 1, 1}, 2, 2},
		{"negatif dan nol", []int{1, -1, 0}, 0, 3},
		{"semua nol", []int{0, 0, 0}, 0, 6},
		{"kosong", []int{}, 0, 0},
		{"nil", nil, 0, 0},
		{"target negatif", []int{-1, -1, 1}, -1, 3},
		{"beberapa awal untuk akhir sama", []int{0, 0, 1}, 1, 3},
		{"tidak ada kecocokan", []int{2, -1, 2}, 4, 0},
		{"satu elemen cocok", []int{3}, 3, 1},
		{"nol tidak menghitung subarray kosong", []int{1}, 0, 0},
		{"jumlah naik turun", []int{3, -2, 5, -3, 1}, 3, 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				original := slices.Clone(tc.nums)
				got := CountSubarraysSum(tc.nums, tc.target)
				assertEqual(t, got, tc.want)
				if !slices.Equal(tc.nums, original) {
					t.Fatalf("input berubah: mendapat %v, semula %v", tc.nums, original)
				}
			})
		})
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("hasil = <%v>, ingin <%v>", got, want)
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

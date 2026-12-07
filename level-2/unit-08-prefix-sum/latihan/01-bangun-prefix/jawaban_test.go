package main

import (
	"slices"
	"testing"
)

func TestPrefixSums(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want []int
	}{
		{"campuran", []int{2, -1, 3}, []int{0, 2, 1, 4}},
		{"nil", nil, []int{0}},
		{"kosong", []int{}, []int{0}},
		{"satu elemen", []int{-5}, []int{0, -5}},
		{"nol", []int{0, 0, 2, 0}, []int{0, 0, 0, 2, 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tc.nums)
				got := PrefixSums(tc.nums)
				if !slices.Equal(got, tc.want) {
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

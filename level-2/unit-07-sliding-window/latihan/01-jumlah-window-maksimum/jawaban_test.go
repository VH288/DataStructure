package main

import (
	"slices"
	"testing"
)

func TestMaxWindowSum(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		k    int
		want int
		ok   bool
	}{
		{"maksimum di jendela terakhir", []int{2, 1, 5, 1, 3}, 3, 9, true},
		{"semua negatif", []int{-4, -2, -7}, 2, -6, true},
		{"ukuran satu", []int{-3, 4, 2}, 1, 4, true},
		{"ukuran sama dengan panjang input", []int{-2, 2}, 2, 0, true},
		{"ukuran nol", []int{4}, 0, 0, false},
		{"ukuran negatif", []int{4}, -1, 0, false},
		{"ukuran melebihi panjang input", []int{4}, 2, 0, false},
		{"slice kosong", []int{}, 1, 0, false},
		{"slice nil", nil, 1, 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tc.nums)
				got, ok := MaxWindowSum(tc.nums, tc.k)
				assertEqual(t, "status", ok, tc.ok)
				assertEqual(t, "jumlah", got, tc.want)
				if !slices.Equal(tc.nums, before) {
					t.Fatalf("input berubah: %v, semula %v", tc.nums, before)
				}
			})
		})
	}
}

func assertEqual[T comparable](t *testing.T, label string, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %v, ingin %v", label, got, want)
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

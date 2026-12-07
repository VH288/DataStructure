package main

import (
	"slices"
	"testing"
)

func TestSum(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want int
	}{
		{name: "campuran", nums: []int{2, -1, 4}, want: 5},
		{name: "nil", nums: nil, want: 0},
		{name: "kosong", nums: []int{}, want: 0},
		{name: "semua_negatif", nums: []int{-2, -3, -4}, want: -9},
		{name: "satu_elemen", nums: []int{7}, want: 7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tc.nums)
				assertEqual(t, Sum(tc.nums), tc.want)
				if !slices.Equal(tc.nums, before) {
					t.Fatalf("input berubah: sebelum %v, sesudah %v", before, tc.nums)
				}
			})
		})
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("hasil = %v; ingin %v", got, want)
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

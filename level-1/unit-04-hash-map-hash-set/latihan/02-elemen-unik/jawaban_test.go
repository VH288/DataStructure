package main

import (
	"slices"
	"testing"
)

func TestUnique(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want []int
	}{
		{name: "duplikat_terpisah", nums: []int{3, 1, 3, 2, 1}, want: []int{3, 1, 2}},
		{name: "nil"},
		{name: "kosong", nums: []int{}},
		{name: "semua_sama", nums: []int{5, 5, 5}, want: []int{5}},
		{name: "sudah_unik", nums: []int{2, 0, -1}, want: []int{2, 0, -1}},
		{name: "negatif_dan_nol_berulang", nums: []int{0, -2, 0, -2, -1}, want: []int{0, -2, -1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tc.nums)
				if got := Unique(tc.nums); !slices.Equal(got, tc.want) {
					t.Fatalf("hasil = %v; ingin %v", got, tc.want)
				}
				if !slices.Equal(tc.nums, before) {
					t.Fatalf("input berubah: %v; semula %v", tc.nums, before)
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

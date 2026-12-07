package main

import (
	"slices"
	"testing"
)

func TestRotateRight(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		k    int
		want []int
	}{
		{name: "dua_langkah", nums: []int{1, 2, 3, 4, 5}, k: 2, want: []int{4, 5, 1, 2, 3}},
		{name: "nil", nums: nil, k: 2, want: nil},
		{name: "kosong", nums: []int{}, k: 0, want: nil},
		{name: "tanpa_rotasi", nums: []int{3, 1, 2}, k: 0, want: []int{3, 1, 2}},
		{name: "lebih_dari_panjang", nums: []int{1, 2, 3}, k: 4, want: []int{3, 1, 2}},
		{name: "putaran_penuh", nums: []int{4, 5, 6}, k: 6, want: []int{4, 5, 6}},
		{name: "satu_elemen", nums: []int{7}, k: 5, want: []int{7}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tc.nums)
				if got := RotateRight(tc.nums, tc.k); !slices.Equal(got, tc.want) {
					t.Fatalf("hasil = %v; ingin %v", got, tc.want)
				}
				if !slices.Equal(tc.nums, before) {
					t.Fatalf("input berubah: sebelum %v, sesudah %v", before, tc.nums)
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

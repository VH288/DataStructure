package main

import (
	"slices"
	"testing"
)

func TestMax(t *testing.T) {
	cases := []struct {
		name   string
		nums   []int
		want   int
		wantOK bool
	}{
		{name: "campuran", nums: []int{3, -2, 7}, want: 7, wantOK: true},
		{name: "nil", nums: nil, want: 0, wantOK: false},
		{name: "kosong", nums: []int{}, want: 0, wantOK: false},
		{name: "semua_negatif", nums: []int{-7, -2, -5}, want: -2, wantOK: true},
		{name: "maksimum_berulang", nums: []int{9, 2, 9, 4}, want: 9, wantOK: true},
		{name: "satu_elemen_nol", nums: []int{0}, want: 0, wantOK: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tc.nums)
				got, ok := Max(tc.nums)
				assertEqual(t, got, tc.want)
				assertEqual(t, ok, tc.wantOK)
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

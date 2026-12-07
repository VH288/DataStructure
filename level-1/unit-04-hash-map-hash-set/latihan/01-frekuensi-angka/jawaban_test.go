package main

import (
	"slices"
	"testing"
)

func TestFrequencies(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want map[int]int
	}{
		{name: "kemunculan_berulang", nums: []int{2, 1, 2}, want: map[int]int{1: 1, 2: 2}},
		{name: "nil", want: nil},
		{name: "kosong", nums: []int{}, want: nil},
		{name: "negatif_dan_nol", nums: []int{-2, 0, -2, -1}, want: map[int]int{-2: 2, -1: 1, 0: 1}},
		{name: "semua_sama", nums: []int{7, 7, 7}, want: map[int]int{7: 3}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tc.nums)
				got := Frequencies(tc.nums)
				assertEqual(t, len(got), len(tc.want))
				for key, wantCount := range tc.want {
					count, ok := got[key]
					if !ok || count != wantCount {
						t.Errorf("kunci %d: jumlah = %d, ada = %t; ingin jumlah %d", key, count, ok, wantCount)
					}
				}
				if !slices.Equal(tc.nums, before) {
					t.Fatalf("input berubah: %v; semula %v", tc.nums, before)
				}
			})
		})
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("hasil = %#v; ingin %#v", got, want)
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

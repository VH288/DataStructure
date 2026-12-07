package main

import (
	"slices"
	"testing"
)

func TestTwoSum(t *testing.T) {
	type result struct {
		i, j int
		ok   bool
	}
	cases := []struct {
		name   string
		nums   []int
		target int
		want   result
	}{
		{name: "contoh", nums: []int{2, 7, 11, 15}, target: 9, want: result{0, 1, true}},
		{name: "nilai_sama_indeks_berbeda", nums: []int{3, 3}, target: 6, want: result{0, 1, true}},
		{name: "tidak_pakai_indeks_sendiri", nums: []int{3}, target: 6, want: result{-1, -1, false}},
		{name: "tidak_ada_pasangan", nums: []int{1, 2, 4}, target: 9, want: result{-1, -1, false}},
		{name: "nil", want: result{-1, -1, false}},
		{name: "kosong", nums: []int{}, want: result{-1, -1, false}},
		{name: "target_negatif", nums: []int{-3, -2, 4}, target: -5, want: result{0, 1, true}},
		{name: "j_terkecil_sebelum_i", nums: []int{1, 3, 5, 7}, target: 8, want: result{1, 2, true}},
		{name: "j_sama_pilih_i_terkecil", nums: []int{2, 2, 5}, target: 7, want: result{0, 2, true}},
		{name: "complement_nol", nums: []int{8, 0, -1}, target: -1, want: result{1, 2, true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tc.nums)
				i, j, ok := TwoSum(tc.nums, tc.target)
				assertEqual(t, result{i, j, ok}, tc.want)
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

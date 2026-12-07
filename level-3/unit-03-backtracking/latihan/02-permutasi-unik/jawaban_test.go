package main

import (
	"slices"
	"testing"
)

func runCase(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("jawaban panic: %v", r)
		}
	}()
	fn()
}

func TestPermuteUnique(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want [][]int
	}{
		{"contoh nilai berulang", []int{1, 1, 2}, [][]int{{1, 1, 2}, {1, 2, 1}, {2, 1, 1}}},
		{"nil", nil, [][]int{{}}},
		{"kosong", []int{}, [][]int{{}}},
		{"satu nilai", []int{7}, [][]int{{7}}},
		{"semua sama", []int{2, 2, 2}, [][]int{{2, 2, 2}}},
		{"negatif dan tidak terurut", []int{1, -1, 1}, [][]int{{-1, 1, 1}, {1, -1, 1}, {1, 1, -1}}},
		{"tanpa duplikat dan tidak terurut", []int{3, 1, 2}, [][]int{{1, 2, 3}, {1, 3, 2}, {2, 1, 3}, {2, 3, 1}, {3, 1, 2}, {3, 2, 1}}},
		{"dua kelompok duplikat", []int{2, 1, 2, 1}, [][]int{{1, 1, 2, 2}, {1, 2, 1, 2}, {1, 2, 2, 1}, {2, 1, 1, 2}, {2, 1, 2, 1}, {2, 2, 1, 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.nums)
				got := PermuteUnique(tt.nums)
				if !slices.Equal(tt.nums, before) {
					t.Errorf("input berubah: %v, semula %v", tt.nums, before)
				}
				if len(got) != len(tt.want) {
					t.Fatalf("jumlah permutasi = %d, ingin %d; hasil %v", len(got), len(tt.want), got)
				}
				for i := range tt.want {
					if !slices.Equal(got[i], tt.want[i]) {
						t.Errorf("permutasi %d = %v, ingin %v", i, got[i], tt.want[i])
					}
				}
			})
		})
	}
}

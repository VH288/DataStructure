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

func TestSubsets(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want [][]int
	}{
		{"contoh", []int{1, 2}, [][]int{{}, {1}, {1, 2}, {2}}},
		{"nil", nil, [][]int{{}}},
		{"kosong", []int{}, [][]int{{}}},
		{"satu nilai", []int{7}, [][]int{{}, {7}}},
		{"tiga nilai tidak terurut", []int{3, 1, 2}, [][]int{{}, {3}, {3, 1}, {3, 1, 2}, {3, 2}, {1}, {1, 2}, {2}}},
		{"nilai negatif dan nol", []int{0, -1, 2}, [][]int{{}, {0}, {0, -1}, {0, -1, 2}, {0, 2}, {-1}, {-1, 2}, {2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.nums)
				got := Subsets(tt.nums)
				if !slices.Equal(tt.nums, before) {
					t.Errorf("nums berubah: %v, semula %v", tt.nums, before)
				}
				if len(got) != len(tt.want) {
					t.Fatalf("jumlah subset = %d, ingin %d; hasil %v", len(got), len(tt.want), got)
				}
				for i := range tt.want {
					if !slices.Equal(got[i], tt.want[i]) {
						t.Errorf("subset ke-%d = %v, ingin %v", i, got[i], tt.want[i])
					}
				}
			})
		})
	}
}

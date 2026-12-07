package main

import (
	"slices"
	"testing"
)

func TestMergeKSorted(t *testing.T) {
	tests := []struct {
		name  string
		lists [][]int
		want  []int
	}{
		{
			name:  "contoh",
			lists: [][]int{{1, 4}, {1, 3}, {2, 6}},
			want:  []int{1, 1, 2, 3, 4, 6},
		},
		{
			name:  "list kosong di tengah",
			lists: [][]int{{1, 4}, {}, {2, 6}},
			want:  []int{1, 2, 4, 6},
		},
		{
			name:  "negatif duplikat dan panjang berbeda",
			lists: [][]int{{-5, -4, 2}, {-4, -4, 0, 3}, {-1}},
			want:  []int{-5, -4, -4, -4, -1, 0, 2, 3},
		},
		{name: "input nil"},
		{name: "tidak ada list", lists: [][]int{}},
		{name: "semua list kosong", lists: [][]int{nil, {}, nil}},
		{name: "satu list", lists: [][]int{{-2, 0, 0, 7}}, want: []int{-2, 0, 0, 7}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := make([][]int, len(tt.lists))
				for i, list := range tt.lists {
					before[i] = slices.Clone(list)
				}

				got := MergeKSorted(tt.lists)
				if !slices.Equal(got, tt.want) {
					t.Fatalf("hasil = %v, ingin %v", got, tt.want)
				}
				for i, list := range tt.lists {
					if !slices.Equal(list, before[i]) {
						t.Fatalf("list %d berubah: hasil %v, semula %v", i, list, before[i])
					}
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

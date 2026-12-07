package main

import (
	"slices"
	"testing"
)

func TestBFSOrder(t *testing.T) {
	cases := []struct {
		name  string
		adj   [][]int
		start int
		want  []int
	}{
		{"empat vertex", [][]int{{1, 2}, {0, 3}, {0}, {1}}, 0, []int{0, 1, 2, 3}},
		{"urutan tetangga mendahului urutan label; lapisan mendahului anak", [][]int{{2, 1}, nil, {3}, nil}, 0, []int{0, 2, 1, 3}},
		{"cycle, self-loop, dan edge duplikat", [][]int{{1, 1, 2}, {0, 3}, {2, 3}, {1}}, 0, []int{0, 1, 2, 3}},
		{"sumber terisolasi", [][]int{{1}, {0}, nil}, 2, []int{2}},
		{"sumber bukan nol; vertex lain tidak terjangkau", [][]int{{1}, nil, {3}, nil}, 2, []int{2, 3}},
		{"sumber negatif", [][]int{{1}, nil}, -1, nil},
		{"sumber tepat di luar batas", [][]int{nil}, 1, nil},
		{"graph kosong", nil, 0, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := make([][]int, len(tc.adj))
				for i, row := range tc.adj {
					before[i] = slices.Clone(row)
				}
				got := BFSOrder(tc.adj, tc.start)
				if !slices.Equal(got, tc.want) {
					t.Fatalf("BFSOrder() = %v, ingin %v", got, tc.want)
				}
				for i, row := range tc.adj {
					if !slices.Equal(row, before[i]) {
						t.Fatalf("input pada baris %d berubah: %v, semula %v", i, row, before[i])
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

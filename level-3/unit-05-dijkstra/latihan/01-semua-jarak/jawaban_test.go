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

func TestShortestDistances(t *testing.T) {
	tests := []struct {
		name   string
		n      int
		edges  [][3]int
		source int
		want   []int
	}{
		{"contoh", 4, [][3]int{{0, 1, 4}, {0, 2, 1}, {2, 1, 2}, {1, 3, 1}, {2, 3, 5}}, 0, []int{0, 3, 1, 4}},
		{"arah edge", 3, [][3]int{{1, 0, 1}, {1, 2, 1}}, 0, []int{0, -1, -1}},
		{"sumber negatif", 3, [][3]int{{0, 1, 1}}, -1, []int{-1, -1, -1}},
		{"sumber melewati batas", 3, [][3]int{{0, 1, 1}}, 3, []int{-1, -1, -1}},
		{"graf kosong", 0, nil, 0, []int{}},
		{"vertex terisolasi dan bobot nol", 4, [][3]int{{0, 1, 0}, {1, 2, 0}}, 0, []int{0, 0, 0, -1}},
		{"edge paralel dan self-loop", 3, [][3]int{{0, 0, 2}, {0, 1, 9}, {0, 1, 2}, {1, 2, 3}}, 0, []int{0, 2, 5}},
		{"perbaikan entri kedaluwarsa", 4, [][3]int{{0, 1, 10}, {0, 2, 1}, {2, 1, 1}, {1, 3, 1}, {2, 3, 20}}, 0, []int{0, 2, 1, 3}},
		{"sumber bukan nol dan jarak melebihi bobot maksimum", 3, [][3]int{{2, 1, 1000}, {1, 0, 700}}, 2, []int{1700, 1000, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.edges)
				got := ShortestDistances(tt.n, tt.edges, tt.source)
				if !slices.Equal(got, tt.want) {
					t.Errorf("hasil = %v, ingin %v", got, tt.want)
				}
				if !slices.Equal(tt.edges, before) {
					t.Errorf("edges berubah: %v, semula %v", tt.edges, before)
				}
			})
		})
	}
}

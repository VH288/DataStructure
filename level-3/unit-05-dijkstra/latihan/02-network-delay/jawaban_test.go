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

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("hasil = %v, ingin %v", got, want)
	}
}

func TestNetworkDelay(t *testing.T) {
	tests := []struct {
		name   string
		n      int
		edges  [][3]int
		source int
		want   int
	}{
		{"contoh", 3, [][3]int{{0, 1, 1}, {1, 2, 2}}, 0, 3},
		{"graf kosong", 0, nil, 0, -1},
		{"satu vertex", 1, nil, 0, 0},
		{"sumber negatif", 3, [][3]int{{0, 1, 1}}, -1, -1},
		{"sumber melewati batas", 3, [][3]int{{0, 1, 1}}, 3, -1},
		{"arah edge", 2, [][3]int{{1, 0, 1}}, 0, -1},
		{"vertex terisolasi", 3, [][3]int{{0, 1, 0}}, 0, -1},
		{"semua bobot nol", 3, [][3]int{{0, 1, 0}, {1, 2, 0}}, 0, 0},
		{"edge paralel dan self-loop", 3, [][3]int{{0, 0, 5}, {0, 1, 8}, {0, 1, 2}, {1, 2, 1}}, 0, 3},
		{"perbaikan entri kedaluwarsa", 4, [][3]int{{0, 1, 10}, {0, 2, 1}, {2, 1, 1}, {1, 3, 1}, {2, 3, 20}}, 0, 3},
		{"maksimum bukan edge atau sisipan terakhir", 4, [][3]int{{0, 1, 7}, {0, 2, 2}, {2, 3, 1}, {3, 1, 9}}, 0, 7},
		{"sumber bukan nol dan waktu melebihi bobot maksimum", 3, [][3]int{{2, 1, 1000}, {1, 0, 700}}, 2, 1700},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.edges)
				assertEqual(t, NetworkDelay(tt.n, tt.edges, tt.source), tt.want)
				if !slices.Equal(tt.edges, before) {
					t.Errorf("edges berubah: %v, semula %v", tt.edges, before)
				}
			})
		})
	}
}

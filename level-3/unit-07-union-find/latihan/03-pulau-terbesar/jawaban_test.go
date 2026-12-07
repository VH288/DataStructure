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
		t.Fatalf("hasil = %v, ingin %v", got, want)
	}
}

func TestLargestIsland(t *testing.T) {
	tests := []struct {
		name string
		grid [][]int
		want int
	}{
		{"contoh diagonal", [][]int{{1, 0}, {0, 1}}, 3},
		{"semua daratan", [][]int{{1, 1}, {1, 1}}, 4},
		{"semua air", [][]int{{0, 0}, {0, 0}}, 1},
		{"representative sama dua arah", [][]int{{1, 1}, {1, 0}}, 4},
		{"representative sama empat arah", [][]int{{1, 1, 1}, {1, 0, 1}, {1, 1, 1}}, 9},
		{"persegi panjang", [][]int{{1, 0, 1}, {1, 0, 1}}, 5},
		{"satu kolom", [][]int{{1}, {0}, {1}, {0}}, 3},
		{"satu daratan", [][]int{{1}}, 1},
		{"satu air", [][]int{{0}}, 1},
		{"grid nil", nil, 0},
		{"grid kosong", [][]int{}, 0},
		{"baris panjang nol", [][]int{{}, {}}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := make([][]int, len(tt.grid))
				for i, row := range tt.grid {
					before[i] = slices.Clone(row)
				}
				got := LargestIsland(tt.grid)
				for i, row := range tt.grid {
					if !slices.Equal(row, before[i]) {
						t.Errorf("baris %d berubah: %v, semula %v", i, row, before[i])
					}
				}
				assertEqual(t, got, tt.want)
			})
		})
	}
}

package main

import (
	"slices"
	"testing"
)

func TestShortestDistance(t *testing.T) {
	cases := []struct {
		name          string
		adj           [][]int
		start, target int
		want          int
	}{
		{"contoh empat vertex", [][]int{{1, 2}, {0, 3}, {0}, {1}}, 0, 3, 2},
		{"cabang pertama lebih panjang", [][]int{{1, 2}, {3}, {4}, {4}, nil}, 0, 4, 2},
		{"edge directed maju", [][]int{{1}, nil}, 0, 1, 1},
		{"edge directed tidak berlaku balik", [][]int{{1}, nil}, 1, 0, -1},
		{"target di luar cycle sumber", [][]int{{1}, {0}, nil}, 0, 2, -1},
		{"sumber sama dengan target", [][]int{nil, nil}, 1, 1, 0},
		{"sumber negatif", [][]int{nil}, -1, 0, -1},
		{"target tepat di luar batas", [][]int{nil}, 0, 1, -1},
		{"dua indeks sama tetapi invalid", [][]int{nil}, 1, 1, -1},
		{"graph kosong", nil, 0, 0, -1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := make([][]int, len(tc.adj))
				for i, row := range tc.adj {
					before[i] = slices.Clone(row)
				}
				assertEqual(t, ShortestDistance(tc.adj, tc.start, tc.target), tc.want)
				for i, row := range tc.adj {
					if !slices.Equal(row, before[i]) {
						t.Fatalf("input pada baris %d berubah: %v, semula %v", i, row, before[i])
					}
				}
			})
		})
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("hasil = %v, ingin %v", got, want)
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

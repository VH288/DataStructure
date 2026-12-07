package main

import (
	"slices"
	"testing"
)

func TestGridDistance(t *testing.T) {
	cases := []struct {
		name          string
		grid          [][]int
		start, target [2]int
		want          int
	}{
		{"grid persegi panjang", [][]int{{0, 0, 1}, {1, 0, 0}}, [2]int{0, 0}, [2]int{1, 2}, 3},
		{"memutar; perlu bergerak ke kiri dan atas", [][]int{{0, 1, 0}, {0, 1, 0}, {0, 0, 0}}, [2]int{0, 2}, [2]int{0, 0}, 6},
		{"diagonal tidak sah", [][]int{{0, 1}, {1, 0}}, [2]int{0, 0}, [2]int{1, 1}, -1},
		{"satu sel jalan; sumber sama dengan target", [][]int{{0}}, [2]int{0, 0}, [2]int{0, 0}, 0},
		{"satu sel dinding; sumber sama dengan target", [][]int{{1}}, [2]int{0, 0}, [2]int{0, 0}, -1},
		{"sumber di dinding", [][]int{{1, 0}}, [2]int{0, 0}, [2]int{0, 1}, -1},
		{"target di dinding", [][]int{{0, 1}}, [2]int{0, 0}, [2]int{0, 1}, -1},
		{"baris sumber negatif", [][]int{{0}}, [2]int{-1, 0}, [2]int{0, 0}, -1},
		{"kolom target di luar batas", [][]int{{0}, {0}}, [2]int{0, 0}, [2]int{0, 1}, -1},
		{"baris tanpa kolom", [][]int{nil, {}}, [2]int{0, 0}, [2]int{0, 0}, -1},
		{"grid kosong", nil, [2]int{0, 0}, [2]int{0, 0}, -1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := make([][]int, len(tc.grid))
				for i, row := range tc.grid {
					before[i] = slices.Clone(row)
				}
				assertEqual(t, GridDistance(tc.grid, tc.start, tc.target), tc.want)
				for i, row := range tc.grid {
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

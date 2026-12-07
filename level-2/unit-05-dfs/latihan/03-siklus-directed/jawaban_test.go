package main

import (
	"slices"
	"testing"
)

func TestHasDirectedCycle(t *testing.T) {
	cases := []struct {
		name string
		adj  [][]int
		want bool
	}{
		{"tiga vertex membentuk siklus", [][]int{{1}, {2}, {0}}, true},
		{"diamond menuju vertex yang sudah selesai", [][]int{{1, 2}, {3}, {3}, nil}, false},
		{"dua arah antara dua vertex membentuk siklus", [][]int{{1}, {0}}, true},
		{"self-loop", [][]int{{0}}, true},
		{"siklus tidak terjangkau dari nol", [][]int{{1}, nil, {3}, {2}}, true},
		{"edge dari sumber baru ke vertex yang sudah selesai", [][]int{nil, {0}}, false},
		{"edge duplikat searah", [][]int{{1, 1}, nil}, false},
		{"graph kosong", nil, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := make([][]int, len(tc.adj))
				for i, row := range tc.adj {
					before[i] = slices.Clone(row)
				}
				assertEqual(t, HasDirectedCycle(tc.adj), tc.want)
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

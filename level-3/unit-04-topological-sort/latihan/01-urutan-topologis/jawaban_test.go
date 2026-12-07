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

func TestTopologicalOrder(t *testing.T) {
	tests := []struct {
		name  string
		n     int
		edges [][2]int
		want  []int
		ok    bool
	}{
		{"contoh dua prasyarat", 4, [][2]int{{0, 2}, {1, 2}, {2, 3}}, []int{0, 1, 2, 3}, true},
		{"vertex baru siap mendahului yang terisolasi", 3, [][2]int{{0, 1}}, []int{0, 1, 2}, true},
		{"urutkan kandidat bukan input edge", 4, [][2]int{{3, 2}, {3, 0}, {3, 1}}, []int{3, 0, 1, 2}, true},
		{"edge duplikat", 3, [][2]int{{1, 2}, {1, 2}}, []int{0, 1, 2}, true},
		{"semua terisolasi", 3, nil, []int{0, 1, 2}, true},
		{"graf kosong", 0, nil, nil, true},
		{"siklus", 2, [][2]int{{0, 1}, {1, 0}}, nil, false},
		{"siklus setelah vertex terisolasi", 3, [][2]int{{1, 2}, {2, 1}}, nil, false},
		{"self-loop", 1, [][2]int{{0, 0}}, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.edges)
				got, ok := TopologicalOrder(tt.n, tt.edges)
				assertEqual(t, ok, tt.ok)
				if !slices.Equal(got, tt.want) {
					t.Errorf("urutan = %v, ingin %v", got, tt.want)
				}
				if !slices.Equal(tt.edges, before) {
					t.Errorf("edges berubah: %v, semula %v", tt.edges, before)
				}
			})
		})
	}
}

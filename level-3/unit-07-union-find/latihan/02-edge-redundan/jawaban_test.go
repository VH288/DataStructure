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

func TestFirstRedundantEdge(t *testing.T) {
	tests := []struct {
		name  string
		n     int
		edges [][2]int
		want  [2]int
		found bool
	}{
		{"contoh", 3, [][2]int{{0, 1}, {1, 2}, {2, 0}}, [2]int{2, 0}, true},
		{"cycle pertama dan orientasi", 5, [][2]int{{0, 1}, {1, 2}, {2, 0}, {3, 3}}, [2]int{2, 0}, true},
		{"self-loop setelah edge lain", 3, [][2]int{{0, 1}, {2, 2}, {1, 0}}, [2]int{2, 2}, true},
		{"self-loop nol", 1, [][2]int{{0, 0}}, [2]int{0, 0}, true},
		{"edge duplikat", 2, [][2]int{{0, 1}, {0, 1}}, [2]int{0, 1}, true},
		{"edge paralel terbalik", 2, [][2]int{{0, 1}, {1, 0}}, [2]int{1, 0}, true},
		{"forest terpisah", 6, [][2]int{{0, 1}, {2, 3}, {3, 4}}, [2]int{0, 0}, false},
		{"graph kosong", 0, nil, [2]int{0, 0}, false},
		{"slice kosong", 3, [][2]int{}, [2]int{0, 0}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.edges)
				got, found := FirstRedundantEdge(tt.n, tt.edges)
				assertEqual(t, got, tt.want)
				assertEqual(t, found, tt.found)
				if !slices.Equal(tt.edges, before) {
					t.Errorf("edges berubah: %v, semula %v", tt.edges, before)
				}
			})
		})
	}
}

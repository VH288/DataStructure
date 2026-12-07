package main

import (
	"slices"
	"testing"
)

func TestCountComponents(t *testing.T) {
	tests := []struct {
		name  string
		n     int
		edges [][2]int
		want  int
	}{
		{"contoh", 5, [][2]int{{0, 1}, {1, 2}, {3, 4}}, 2},
		{"tanpa vertex", 0, nil, 0},
		{"semua terisolasi", 3, nil, 3},
		{"cycle dan self-loop terpisah", 4, [][2]int{{0, 1}, {1, 2}, {2, 0}, {3, 3}}, 2},
		{"edge terbalik tetap terhubung", 4, [][2]int{{3, 2}, {2, 1}, {1, 0}}, 1},
		{"parallel edge setelah vertex terisolasi", 5, [][2]int{{4, 2}, {4, 2}, {2, 3}}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.edges)
				assertEqual(t, CountComponents(tt.n, tt.edges), tt.want)
				if !slices.Equal(tt.edges, before) {
					t.Fatalf("edges berubah: %v, semula %v", tt.edges, before)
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

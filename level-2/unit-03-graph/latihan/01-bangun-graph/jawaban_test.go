package main

import (
	"slices"
	"testing"
)

func TestBuildUndirected(t *testing.T) {
	tests := []struct {
		name  string
		n     int
		edges [][2]int
		want  [][]int
	}{
		{"contoh", 3, [][2]int{{0, 1}, {1, 2}}, [][]int{{1}, {0, 2}, {1}}},
		{"tanpa vertex", 0, nil, nil},
		{"semua terisolasi", 3, nil, [][]int{{}, {}, {}}},
		{"sebagian terisolasi", 4, [][2]int{{2, 0}}, [][]int{{2}, {}, {0}, {}}},
		{"urutan dan parallel edge", 3, [][2]int{{0, 2}, {1, 0}, {0, 2}}, [][]int{{2, 1, 2}, {0}, {0, 0}}},
		{"self-loop di antara edge biasa", 3, [][2]int{{2, 0}, {2, 2}, {1, 2}}, [][]int{{2}, {2}, {0, 2, 2, 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.edges)
				got := BuildUndirected(tt.n, tt.edges)
				assertEqual(t, len(got), len(tt.want))
				for i, row := range tt.want {
					if !slices.Equal(got[i], row) {
						t.Fatalf("baris %d = %v, ingin %v", i, got[i], row)
					}
				}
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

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

func TestShortestPath(t *testing.T) {
	tests := []struct {
		name           string
		n              int
		edges          [][3]int
		source, target int
		wantCost       int
	}{
		{"contoh dan parent diperbarui", 4, [][3]int{{0, 1, 4}, {0, 2, 1}, {2, 1, 2}, {1, 3, 1}, {2, 3, 5}}, 0, 3, 4},
		{"alternatif optimum", 4, [][3]int{{0, 1, 2}, {1, 3, 3}, {0, 2, 2}, {2, 3, 3}}, 0, 3, 5},
		{"lebih banyak langkah lebih murah", 4, [][3]int{{0, 3, 9}, {0, 1, 2}, {1, 2, 2}, {2, 3, 2}}, 0, 3, 6},
		{"siklus nol dan parent seri", 4, [][3]int{{0, 1, 0}, {0, 2, 0}, {1, 2, 0}, {2, 1, 0}, {1, 3, 1}, {2, 3, 1}}, 0, 3, 1},
		{"paralel mahal dahulu", 3, [][3]int{{0, 1, 8}, {0, 1, 2}, {1, 2, 3}}, 0, 2, 5},
		{"paralel murah dahulu", 3, [][3]int{{0, 1, 2}, {0, 1, 8}, {1, 2, 3}}, 0, 2, 5},
		{"arah tidak dapat dibalik", 3, [][3]int{{0, 1, 1}, {1, 2, 1}}, 2, 0, -1},
		{"vertex terisolasi", 3, [][3]int{{0, 1, 1}}, 0, 2, -1},
		{"sama dengan siklus nol", 3, [][3]int{{1, 2, 0}, {2, 1, 0}, {1, 1, 0}}, 1, 1, 0},
		{"singleton", 1, nil, 0, 0, 0},
		{"graph kosong", 0, nil, 0, 0, -1},
		{"source negatif", 2, [][3]int{{0, 1, 1}}, -1, 1, -1},
		{"source di luar batas", 2, nil, 2, 0, -1},
		{"target negatif", 2, nil, 0, -1, -1},
		{"target di luar batas", 2, nil, 0, 2, -1},
		{"batas vertex dan bobot", 1000, [][3]int{{999, 41, 1000}, {41, 0, 1000}}, 999, 0, 2000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.edges)
				path, cost := ShortestPath(tt.n, tt.edges, tt.source, tt.target)
				if !slices.Equal(tt.edges, before) {
					t.Errorf("edges berubah: %v, semula %v", tt.edges, before)
				}
				assertEqual(t, cost, tt.wantCost)
				if tt.wantCost == -1 {
					if !slices.Equal(path, []int{}) {
						t.Errorf("jalur = %v, ingin kosong", path)
					}
					return
				}
				if tt.source == tt.target {
					if !slices.Equal(path, []int{tt.source}) {
						t.Errorf("jalur = %v, ingin [%d]", path, tt.source)
					}
					return
				}
				if len(path) == 0 {
					t.Fatal("jalur terjangkau tidak boleh kosong")
				}
				assertEqual(t, path[0], tt.source)
				assertEqual(t, path[len(path)-1], tt.target)
				total := 0
				for i := 1; i < len(path); i++ {
					minWeight := -1
					for _, edge := range before {
						if edge[0] == path[i-1] && edge[1] == path[i] && (minWeight == -1 || edge[2] < minWeight) {
							minWeight = edge[2]
						}
					}
					if minWeight == -1 {
						t.Fatalf("tidak ada edge %d -> %d pada jalur %v", path[i-1], path[i], path)
					}
					total += minWeight
				}
				assertEqual(t, total, tt.wantCost)
			})
		})
	}
}

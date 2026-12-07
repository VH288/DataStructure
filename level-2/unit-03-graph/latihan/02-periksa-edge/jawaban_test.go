package main

import (
	"slices"
	"testing"
)

func TestHasEdge(t *testing.T) {
	tests := []struct {
		name string
		adj  [][]int
		u, v int
		want bool
	}{
		{"contoh", [][]int{{1}, {}}, 0, 1, true},
		{"arah sebaliknya dan baris kosong", [][]int{{1}, {}}, 1, 0, false},
		{"arah salah dengan baris berisi", [][]int{{1}, {2}, {}}, 1, 0, false},
		{"hanya ada jalur tidak langsung", [][]int{{1}, {2}, {}}, 0, 2, false},
		{"target di akhir baris tak terurut", [][]int{{2, 1}, {}, {}}, 0, 1, true},
		{"self-loop", [][]int{{0}}, 0, 0, true},
		{"u sama dengan v tanpa self-loop", [][]int{{1}, {}}, 0, 0, false},
		{"asal negatif", [][]int{{0}}, -1, 0, false},
		{"asal di luar batas", [][]int{{0}}, 1, 0, false},
		{"tujuan negatif", [][]int{{0}}, 0, -1, false},
		{"tujuan di luar batas", [][]int{{0}}, 0, 1, false},
		{"graph nil", nil, 0, 0, false},
		{"graph kosong", [][]int{}, 0, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := make([][]int, len(tt.adj))
				for i, row := range tt.adj {
					before[i] = slices.Clone(row)
				}
				assertEqual(t, HasEdge(tt.adj, tt.u, tt.v), tt.want)
				for i, row := range tt.adj {
					if !slices.Equal(row, before[i]) {
						t.Fatalf("baris %d berubah: %v, semula %v", i, row, before[i])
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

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

func TestSubmatrixSums(t *testing.T) {
	tests := []struct {
		name    string
		matrix  [][]int
		queries [][4]int
		want    []int
	}{
		{"contoh", [][]int{{1, 2}, {3, 4}}, [][4]int{{0, 0, 1, 1}, {1, 0, 1, 1}}, []int{10, 7}},
		{"persegi panjang negatif dan duplikat", [][]int{{2, -3, 4}, {5, 6, -7}}, [][4]int{{0, 1, 1, 2}, {1, 2, 1, 2}, {0, 1, 1, 2}}, []int{0, -7, 0}},
		{"nil", nil, nil, []int{}},
		{"baris tanpa kolom", [][]int{{}, {}}, [][4]int{}, []int{}},
		{"query kosong", [][]int{{1, 2}, {3, 4}}, [][4]int{}, []int{}},
		{"sudut dan tepi", [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}, [][4]int{{0, 0, 0, 0}, {0, 1, 1, 2}, {1, 0, 2, 1}, {2, 2, 2, 2}, {0, 0, 2, 2}}, []int{1, 16, 24, 9, 45}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				matrixBefore := slices.Clone(tt.matrix)
				for i := range matrixBefore {
					matrixBefore[i] = slices.Clone(tt.matrix[i])
				}
				queriesBefore := slices.Clone(tt.queries)
				got := SubmatrixSums(tt.matrix, tt.queries)
				if !slices.Equal(got, tt.want) {
					t.Errorf("hasil = %v, ingin %v", got, tt.want)
				}
				if len(tt.matrix) != len(matrixBefore) {
					t.Fatalf("jumlah baris matriks berubah")
				}
				for i := range matrixBefore {
					if !slices.Equal(tt.matrix[i], matrixBefore[i]) {
						t.Errorf("baris matriks %d berubah: %v, semula %v", i, tt.matrix[i], matrixBefore[i])
					}
				}
				if !slices.Equal(tt.queries, queriesBefore) {
					t.Errorf("queries berubah: %v, semula %v", tt.queries, queriesBefore)
				}
			})
		})
	}
}

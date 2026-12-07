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

func TestSolveNQueens(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want [][]string
	}{
		{"contoh dan urutan DFS", 4, [][]string{{".Q..", "...Q", "Q...", "..Q."}, {"..Q.", "Q...", "...Q", ".Q.."}}},
		{"satu ratu", 1, [][]string{{"Q"}}},
		{"jebakan dua ratu", 2, [][]string{}},
		{"jebakan tiga ratu", 3, [][]string{}},
		{"batas papan kosong", 0, [][]string{{}}},
		{"lima ratu dan urutan", 5, [][]string{
			{"Q....", "..Q..", "....Q", ".Q...", "...Q."},
			{"Q....", "...Q.", ".Q...", "....Q", "..Q.."},
			{".Q...", "...Q.", "Q....", "..Q..", "....Q"},
			{".Q...", "....Q", "..Q..", "Q....", "...Q."},
			{"..Q..", "Q....", "...Q.", ".Q...", "....Q"},
			{"..Q..", "....Q", ".Q...", "...Q.", "Q...."},
			{"...Q.", "Q....", "..Q..", "....Q", ".Q..."},
			{"...Q.", ".Q...", "....Q", "..Q..", "Q...."},
			{"....Q", ".Q...", "...Q.", "Q....", "..Q.."},
			{"....Q", "..Q..", "Q....", "...Q.", ".Q..."},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				got := SolveNQueens(tt.n)
				if len(got) != len(tt.want) {
					t.Fatalf("hasil = %v, ingin %v", got, tt.want)
				}
				for i := range tt.want {
					if !slices.Equal(got[i], tt.want[i]) {
						t.Errorf("papan %d = %v, ingin %v", i, got[i], tt.want[i])
					}
				}
			})
		})
	}
}

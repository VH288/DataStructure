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

func TestMinCoins(t *testing.T) {
	tests := []struct {
		name   string
		coins  []int
		amount int
		want   int
	}{
		{"contoh", []int{1, 2, 5}, 11, 3},
		{"tidak terjangkau", []int{2}, 3, -1},
		{"nol dan nil", nil, 0, 0},
		{"nol dan kosong", []int{}, 0, 0},
		{"positif dan nil", nil, 3, -1},
		{"positif dan kosong", []int{}, 3, -1},
		{"nol dengan koin", []int{2, 5}, 0, 0},
		{"koin berulang", []int{2}, 4, 2},
		{"jebakan greedy", []int{1, 3, 4}, 6, 2},
		{"tidak terurut dan duplikat", []int{5, 1, 5, 2}, 11, 3},
		{"semua koin terlalu besar", []int{5, 7}, 3, -1},
		{"batas amount", []int{1000, 1}, 10000, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.coins)
				got := MinCoins(tt.coins, tt.amount)
				assertEqual(t, got, tt.want)
				if !slices.Equal(tt.coins, before) {
					t.Errorf("input berubah: %v, semula %v", tt.coins, before)
				}
			})
		})
	}
}

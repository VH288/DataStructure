package main

import "testing"

func TestDigitSum(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{"nol di tengah", 1203, 6},
		{"nol", 0, 0},
		{"satu digit", 7, 7},
		{"nol di akhir", 1200, 3},
		{"batas atas", 1_000_000, 1},
		{"digit berulang", 999_999, 54},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, DigitSum(tt.n), tt.want)
			})
		})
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

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("hasil = %v, ingin %v", got, want)
	}
}

package main

import "testing"

func TestFactorial(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int64
	}{
		{"lima", 5, 120},
		{"nol", 0, 1},
		{"satu", 1, 1},
		{"dua", 2, 2},
		{"batas atas int64", 20, 2432902008176640000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, Factorial(tt.n), tt.want)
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

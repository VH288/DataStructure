package main

import "testing"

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

func TestFibonacci(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int64
	}{
		{"contoh", 10, 55},
		{"nol", 0, 0},
		{"satu", 1, 1},
		{"dua", 2, 1},
		{"tiga", 3, 2},
		{"melewati int32", 47, 2971215073},
		{"batas maksimum", 90, 2880067194370816120},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, Fibonacci(tt.n), tt.want)
			})
		})
	}
}

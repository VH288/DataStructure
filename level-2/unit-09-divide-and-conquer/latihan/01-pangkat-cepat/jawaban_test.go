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

func TestPower(t *testing.T) {
	tests := []struct {
		name string
		base int64
		exp  int
		want int64
	}{
		{"contoh", 2, 10, 1024},
		{"eksponen nol", 7, 0, 1},
		{"nol pangkat nol", 0, 0, 1},
		{"basis negatif eksponen ganjil", -2, 3, -8},
		{"basis negatif eksponen genap", -2, 4, 16},
		{"basis nol eksponen positif", 0, 5, 0},
		{"eksponen satu", 7, 1, 7},
		{"hasil melebihi int32", 3, 21, 10460353203},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, Power(tt.base, tt.exp), tt.want)
			})
		})
	}
}

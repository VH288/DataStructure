package main

import "testing"

func TestHalvingSteps(t *testing.T) {
	cases := []struct {
		name string
		n    int
		want int
	}{
		{name: "pangkat_dua", n: 16, want: 4},
		{name: "ganjil", n: 7, want: 2},
		{name: "satu_pembagian", n: 2, want: 1},
		{name: "satu", n: 1, want: 0},
		{name: "nol", n: 0, want: 0},
		{name: "batas_atas", n: 1_000_000, want: 19},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, HalvingSteps(tc.n), tc.want)
			})
		})
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("hasil = %v; ingin %v", got, want)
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

package main

import "testing"

func TestCountPairs(t *testing.T) {
	cases := []struct {
		name string
		n    int64
		want int64
	}{
		{name: "lima_indeks", n: 5, want: 10},
		{name: "nol_indeks", n: 0, want: 0},
		{name: "satu_indeks", n: 1, want: 0},
		{name: "dua_indeks", n: 2, want: 1},
		{name: "batas_atas", n: 1_000_000, want: 499_999_500_000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, CountPairs(tc.n), tc.want)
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

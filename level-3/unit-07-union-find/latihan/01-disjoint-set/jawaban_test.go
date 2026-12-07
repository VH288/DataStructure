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

func assertEqual[T comparable](t *testing.T, operation string, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %v, ingin %v", operation, got, want)
	}
}

func TestDisjointSet(t *testing.T) {
	tests := []struct {
		name string
		n    int
		run  func(*testing.T, *DisjointSet)
	}{
		{"urutan contoh", 5, func(t *testing.T, d *DisjointSet) {
			assertEqual(t, "Components awal", d.Components(), 5)
			assertEqual(t, "Union(0, 1)", d.Union(0, 1), true)
			assertEqual(t, "Union(1, 2)", d.Union(1, 2), true)
			assertEqual(t, "Connected(0, 2)", d.Connected(0, 2), true)
			assertEqual(t, "Connected(0, 4)", d.Connected(0, 4), false)
			assertEqual(t, "representative 0 dan 2 sama", d.Find(0) == d.Find(2), true)
			assertEqual(t, "representative 0 dan 4 berbeda", d.Find(0) != d.Find(4), true)
			assertEqual(t, "Components akhir", d.Components(), 3)
		}},
		{"kosong", 0, func(t *testing.T, d *DisjointSet) {
			assertEqual(t, "Components kosong", d.Components(), 0)
		}},
		{"satu elemen dan union diri sendiri", 1, func(t *testing.T, d *DisjointSet) {
			assertEqual(t, "Components awal", d.Components(), 1)
			assertEqual(t, "Connected(0, 0)", d.Connected(0, 0), true)
			assertEqual(t, "Union(0, 0)", d.Union(0, 0), false)
			assertEqual(t, "Find(0) stabil", d.Find(0), d.Find(0))
			assertEqual(t, "Components akhir", d.Components(), 1)
		}},
		{"union berulang dan transitif", 4, func(t *testing.T, d *DisjointSet) {
			assertEqual(t, "Union(0, 1)", d.Union(0, 1), true)
			assertEqual(t, "Union(1, 0)", d.Union(1, 0), false)
			assertEqual(t, "Union(1, 2)", d.Union(1, 2), true)
			assertEqual(t, "Union(0, 2)", d.Union(0, 2), false)
			assertEqual(t, "Union(2, 2)", d.Union(2, 2), false)
			assertEqual(t, "Components", d.Components(), 2)
			assertEqual(t, "Connected(2, 0)", d.Connected(2, 0), true)
			assertEqual(t, "Connected(2, 3)", d.Connected(2, 3), false)
		}},
		{"beberapa komponen lalu digabung", 6, func(t *testing.T, d *DisjointSet) {
			assertEqual(t, "Union(0, 1)", d.Union(0, 1), true)
			assertEqual(t, "Union(2, 3)", d.Union(2, 3), true)
			assertEqual(t, "Union(4, 5)", d.Union(4, 5), true)
			assertEqual(t, "Components sebelum gabung", d.Components(), 3)
			assertEqual(t, "representative berbeda", d.Find(1) != d.Find(3), true)
			assertEqual(t, "Union(1, 3)", d.Union(1, 3), true)
			assertEqual(t, "representative sama", d.Find(0) == d.Find(2), true)
			assertEqual(t, "Connected(0, 5)", d.Connected(0, 5), false)
			assertEqual(t, "Union(5, 2)", d.Union(5, 2), true)
			assertEqual(t, "Connected(4, 0)", d.Connected(4, 0), true)
			assertEqual(t, "representative akhir sama", d.Find(4) == d.Find(0), true)
			assertEqual(t, "Components akhir", d.Components(), 1)
		}},
		{"instance independen", 3, func(t *testing.T, d *DisjointSet) {
			other := NewDisjointSet(3)
			assertEqual(t, "Union pertama", d.Union(0, 1), true)
			assertEqual(t, "instance lain belum terhubung", other.Connected(0, 1), false)
			assertEqual(t, "komponen instance lain", other.Components(), 3)
			assertEqual(t, "Union instance lain", other.Union(1, 2), true)
			assertEqual(t, "instance pertama tetap terpisah", d.Connected(1, 2), false)
			assertEqual(t, "komponen instance pertama", d.Components(), 2)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() { tt.run(t, NewDisjointSet(tt.n)) })
		})
	}
}

package main

import (
	"slices"
	"testing"
)

func TestHasCycle(t *testing.T) {
	tests := []struct {
		name   string
		nodes  []Node
		lastTo int // Indeks tujuan link terakhir; -1 berarti nil.
		want   bool
	}{
		{"siklus kembali ke node kedua", []Node{{Value: 1}, {Value: 2}, {Value: 3}, {Value: 4}}, 1, true},
		{"asiklik panjang genap", []Node{{Value: 1}, {Value: 2}, {Value: 3}, {Value: 4}}, -1, false},
		{"self loop", []Node{{Value: 7}}, 0, true},
		{"nil", nil, -1, false},
		{"satu node tanpa siklus", []Node{{Value: 7}}, -1, false},
		{"nilai sama bukan siklus", []Node{{Value: 5}, {Value: 5}, {Value: 5}}, -1, false},
		{"siklus dua node kembali ke head", []Node{{Value: 3}, {Value: 4}}, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				nodes := slices.Clone(tt.nodes)
				var head *Node
				if len(nodes) > 0 {
					head = &nodes[0]
				}
				for i := 1; i < len(nodes); i++ {
					nodes[i-1].Next = &nodes[i]
				}
				if tt.lastTo >= 0 {
					nodes[len(nodes)-1].Next = &nodes[tt.lastTo]
				}

				original := slices.Clone(nodes)
				assertEqual(t, HasCycle(head), tt.want)
				// Cek fixture langsung tanpa mengikuti link siklik.
				for i := range nodes {
					if nodes[i] != original[i] {
						t.Fatalf("node %d berubah: Value/Next = %d/%p, ingin %d/%p",
							i, nodes[i].Value, nodes[i].Next, original[i].Value, original[i].Next)
					}
				}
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

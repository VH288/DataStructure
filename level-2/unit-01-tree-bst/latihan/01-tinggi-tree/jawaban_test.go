package main

import "testing"

func TestHeight(t *testing.T) {
	tests := []struct {
		name string
		root *Node
		want int
	}{
		{"root dengan dua leaf", &Node{Value: 2, Left: &Node{Value: 1}, Right: &Node{Value: 3}}, 2},
		{"nil", nil, 0},
		{"satu node", &Node{Value: 0}, 1},
		{"rantai tiga node", &Node{Value: 1, Left: &Node{Value: 2, Right: &Node{Value: 3}}}, 3},
		{"cabang kanan lebih dalam", &Node{Value: 1, Left: &Node{Value: 2}, Right: &Node{Value: 3, Left: &Node{Value: 4}}}, 3},
		{"cabang kiri lebih dalam dengan nilai sama", &Node{Value: -2, Left: &Node{Value: -2, Left: &Node{Value: -2}}, Right: &Node{Value: -2}}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, Height(tt.root), tt.want)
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

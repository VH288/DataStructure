package main

import "testing"

func TestContainsBST(t *testing.T) {
	tests := []struct {
		name   string
		root   *Node
		target int
		want   bool
	}{
		{"ketemu di kanan", &Node{Value: 5, Left: &Node{Value: 3}, Right: &Node{Value: 7}}, 7, true},
		{"nilai di antara node tidak ada", &Node{Value: 5, Left: &Node{Value: 3}, Right: &Node{Value: 7}}, 4, false},
		{"nil", nil, 5, false},
		{"ketemu di root", &Node{Value: -4, Left: &Node{Value: -7}}, -4, true},
		{"target negatif lewat kiri lalu kanan", &Node{Value: 5, Left: &Node{Value: -7, Right: &Node{Value: -3}}}, -3, true},
		{"satu node bernilai nol", &Node{Value: 0}, 0, true},
		{"nol tidak ada", &Node{Value: -3, Right: &Node{Value: 2}}, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, ContainsBST(tt.root, tt.target), tt.want)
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

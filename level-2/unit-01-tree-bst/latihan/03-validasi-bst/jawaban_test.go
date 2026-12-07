package main

import "testing"

func TestIsValidBST(t *testing.T) {
	tests := []struct {
		name string
		root *Node
		want bool
	}{
		{"nil", nil, true},
		{"tree tiga node valid", &Node{Value: 5, Left: &Node{Value: 3}, Right: &Node{Value: 7}}, true},
		{"subtree kanan melanggar batas bawah", &Node{Value: 5, Right: &Node{Value: 7, Left: &Node{Value: 4}}}, false},
		{"subtree kiri melanggar batas atas", &Node{Value: 5, Left: &Node{Value: 3, Right: &Node{Value: 6}}}, false},
		{"duplikat anak kiri", &Node{Value: 5, Left: &Node{Value: 5}}, false},
		{"duplikat leluhur di subtree kanan", &Node{Value: 5, Right: &Node{Value: 7, Left: &Node{Value: 5}}}, false},
		{"rantai kanan valid", &Node{Value: 1, Right: &Node{Value: 2, Right: &Node{Value: 3}}}, true},
		{"nilai batas input sah", &Node{Value: 0, Left: &Node{Value: -1000, Right: &Node{Value: -1}}, Right: &Node{Value: 1000, Left: &Node{Value: 1}}}, true},
		{"satu node", &Node{Value: -1}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, IsValidBST(tt.root), tt.want)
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

package main

import "testing"

func TestReverse(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   []int // Indeks node asli dalam urutan hasil.
	}{
		{"tiga node", []int{1, 2, 3}, []int{2, 1, 0}},
		{"nil", nil, nil},
		{"satu node", []int{7}, []int{0}},
		{"dua node bernilai sama", []int{4, 4}, []int{1, 0}},
		{"empat node termasuk duplikat", []int{0, -2, 8, 0}, []int{3, 2, 1, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				nodes := make([]Node, len(tt.values))
				var head *Node
				if len(nodes) > 0 {
					head = &nodes[0]
				}
				for i, value := range tt.values {
					nodes[i].Value = value
					if i+1 < len(nodes) {
						nodes[i].Next = &nodes[i+1]
					}
				}

				node := Reverse(head)
				for pos, i := range tt.want {
					if node != &nodes[i] {
						t.Fatalf("posisi %d: pointer = %p, ingin node asli %p", pos, node, &nodes[i])
					}
					assertEqual(t, node.Value, tt.values[i])
					node = node.Next
				}
				assertEqual(t, node, (*Node)(nil))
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

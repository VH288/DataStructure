package main

import (
	"slices"
	"testing"
)

func TestFromSlice(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   []int
	}{
		{"urutan asli", []int{1, 2, 3}, []int{1, 2, 3}},
		{"nil", nil, nil},
		{"slice kosong", []int{}, nil},
		{"satu elemen negatif", []int{-4}, []int{-4}},
		{"duplikat dan nol", []int{3, 3, 0}, []int{3, 3, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				original := slices.Clone(tt.values)
				node := FromSlice(tt.values)
				for i, want := range tt.want {
					if node == nil {
						t.Fatalf("list berakhir sebelum indeks %d", i)
					}
					assertEqual(t, node.Value, want)
					node = node.Next
				}
				assertEqual(t, node, (*Node)(nil))
				if !slices.Equal(tt.values, original) {
					t.Fatalf("input berubah: %v, sebelumnya %v", tt.values, original)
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

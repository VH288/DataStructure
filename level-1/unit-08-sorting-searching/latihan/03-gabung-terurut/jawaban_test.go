package main

import (
	"slices"
	"testing"
)

func TestMergeSorted(t *testing.T) {
	tests := []struct {
		name string
		a, b []int
		want []int
	}{
		{"duplikat", []int{1, 3, 3}, []int{2, 3}, []int{1, 2, 3, 3, 3}},
		{"keduanya kosong", nil, []int{}, []int{}},
		{"pertama kosong", nil, []int{-2, 1, 1}, []int{-2, 1, 1}},
		{"kedua kosong", []int{-3, 0}, nil, []int{-3, 0}},
		{"sisa pertama", []int{1, 4, 5, 6}, []int{2, 3}, []int{1, 2, 3, 4, 5, 6}},
		{"sisa kedua", []int{1, 2}, []int{0, 3, 4, 5}, []int{0, 1, 2, 3, 4, 5}},
		{"negatif dan sama", []int{-3, -1, -1}, []int{-3, -2, -1}, []int{-3, -3, -2, -1, -1, -1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				aBefore := append([]int(nil), tt.a...)
				bBefore := append([]int(nil), tt.b...)
				got := MergeSorted(tt.a, tt.b)
				if !slices.Equal(got, tt.want) {
					t.Errorf("hasil = %v, ingin %v", got, tt.want)
				}
				if !slices.Equal(tt.a, aBefore) || !slices.Equal(tt.b, bBefore) {
					t.Errorf("input berubah: a = %v, b = %v", tt.a, tt.b)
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

package main

import (
	"slices"
	"testing"
)

func runCase(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("jawaban panic: %v", r)
		}
	}()
	fn()
}

func TestMergeSort(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{"contoh", []int{5, 1, 4, 1}, []int{1, 1, 4, 5}},
		{"nil", nil, nil},
		{"slice kosong", []int{}, nil},
		{"satu elemen", []int{7}, []int{7}},
		{"sudah terurut", []int{-3, 0, 4}, []int{-3, 0, 4}},
		{"terbalik", []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{"negatif dan duplikat", []int{0, -2, 3, -5, -2}, []int{-5, -2, -2, 0, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.nums)
				got := MergeSort(tt.nums)
				if !slices.Equal(got, tt.want) {
					t.Errorf("hasil = %v, ingin %v", got, tt.want)
				}
				if !slices.Equal(tt.nums, before) {
					t.Errorf("input berubah: %v, semula %v", tt.nums, before)
				}
			})
		})
	}
}

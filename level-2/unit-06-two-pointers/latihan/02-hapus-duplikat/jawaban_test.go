package main

import (
	"slices"
	"testing"
)

func TestRemoveDuplicates(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want []int
	}{
		{"beberapa kelompok duplikat", []int{1, 1, 2, 2, 3}, []int{1, 2, 3}},
		{"semua sama", []int{5, 5, 5}, []int{5}},
		{"sudah unik", []int{-3, 0, 2}, []int{-3, 0, 2}},
		{"kelompok duplikat di ekor", []int{-4, -4, -2, 0, 0, 0}, []int{-4, -2, 0}},
		{"satu elemen nol", []int{0}, []int{0}},
		{"slice kosong", []int{}, nil},
		{"slice nil", nil, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				k := RemoveDuplicates(tc.nums)
				assertEqual(t, k, len(tc.want))
				if got := tc.nums[:k]; !slices.Equal(got, tc.want) {
					t.Fatalf("prefiks = %v, ingin %v", got, tc.want)
				}
			})
		})
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("hasil = %v, ingin %v", got, want)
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

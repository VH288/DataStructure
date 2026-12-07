package main

import (
	"slices"
	"testing"
)

func TestHasPath(t *testing.T) {
	cases := []struct {
		name          string
		adj           [][]int
		start, target int
		want          bool
	}{
		{"target beberapa edge dari sumber", [][]int{{1, 2}, {3}, nil, nil}, 0, 3, true},
		{"target tidak terjangkau dari sumber", [][]int{{1, 2}, {3}, nil, nil}, 2, 3, false},
		{"arah balik tidak ada", [][]int{{1}, nil}, 1, 0, false},
		{"cabang pertama buntu tetapi cabang kedua berhasil", [][]int{{1, 2}, nil, {3}, nil}, 0, 3, true},
		{"siklus tidak mencapai target", [][]int{{1, 1}, {0}, nil}, 0, 2, false},
		{"sumber terisolasi sama dengan target", [][]int{{1}, nil, nil}, 2, 2, true},
		{"sumber negatif", [][]int{nil}, -1, 0, false},
		{"target tepat di luar batas", [][]int{nil}, 0, 1, false},
		{"sumber dan target sama tetapi invalid", [][]int{nil}, 1, 1, false},
		{"graph kosong", nil, 0, 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				before := make([][]int, len(tc.adj))
				for i, row := range tc.adj {
					before[i] = slices.Clone(row)
				}
				assertEqual(t, HasPath(tc.adj, tc.start, tc.target), tc.want)
				for i, row := range tc.adj {
					if !slices.Equal(row, before[i]) {
						t.Fatalf("input pada baris %d berubah: %v, semula %v", i, row, before[i])
					}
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

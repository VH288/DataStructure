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

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("hasil = %v, ingin %v", got, want)
	}
}

func TestMaxActivities(t *testing.T) {
	tests := []struct {
		name      string
		intervals [][2]int
		want      int
	}{
		{"contoh", [][2]int{{1, 3}, {2, 5}, {3, 4}, {4, 7}}, 3},
		{"nil", nil, 0},
		{"kosong", [][2]int{}, 0},
		{"seluruhnya tumpang tindih", [][2]int{{1, 6}, {2, 7}, {3, 8}}, 1},
		{"negatif dan tidak terurut", [][2]int{{-1, 2}, {-5, -3}, {-4, 0}, {-3, -1}}, 3},
		{"durasi terpendek menghalangi dua aktivitas", [][2]int{{0, 4}, {4, 8}, {3, 5}}, 2},
		{"mulai paling awal menghalangi tiga aktivitas", [][2]int{{0, 9}, {4, 7}, {1, 4}, {7, 8}}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.intervals)
				got := MaxActivities(tt.intervals)
				assertEqual(t, got, tt.want)
				if !slices.Equal(tt.intervals, before) {
					t.Errorf("intervals berubah: %v, semula %v", tt.intervals, before)
				}
			})
		})
	}
}

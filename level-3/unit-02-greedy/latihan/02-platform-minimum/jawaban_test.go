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

func TestMinPlatforms(t *testing.T) {
	tests := []struct {
		name       string
		arrivals   []int
		departures []int
		want       int
	}{
		{"contoh", []int{1, 2, 5}, []int{4, 3, 6}, 2},
		{"nil", nil, nil, 0},
		{"kosong", []int{}, []int{}, 0},
		{"tanpa tumpang tindih", []int{1, 4, 7}, []int{3, 6, 9}, 1},
		{"seluruhnya tumpang tindih dan tidak terurut", []int{3, 1, 2}, []int{6, 5, 4}, 3},
		{"kedatangan sama waktu dengan keberangkatan", []int{1, 3}, []int{3, 4}, 1},
		{"beberapa keberangkatan dan kedatangan seri", []int{1, 1, 3, 3}, []int{3, 3, 5, 5}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				beforeArrivals := slices.Clone(tt.arrivals)
				beforeDepartures := slices.Clone(tt.departures)
				got := MinPlatforms(tt.arrivals, tt.departures)
				assertEqual(t, got, tt.want)
				if !slices.Equal(tt.arrivals, beforeArrivals) {
					t.Errorf("arrivals berubah: %v, semula %v", tt.arrivals, beforeArrivals)
				}
				if !slices.Equal(tt.departures, beforeDepartures) {
					t.Errorf("departures berubah: %v, semula %v", tt.departures, beforeDepartures)
				}
			})
		})
	}
}

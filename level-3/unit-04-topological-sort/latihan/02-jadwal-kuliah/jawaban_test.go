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

func TestCanFinish(t *testing.T) {
	tests := []struct {
		name          string
		numCourses    int
		prerequisites [][2]int
		want          bool
	}{
		{"satu prasyarat", 2, [][2]int{{1, 0}}, true},
		{"dua kuliah saling mensyaratkan", 2, [][2]int{{1, 0}, {0, 1}}, false},
		{"nol mata kuliah", 0, nil, true},
		{"tanpa prasyarat", 3, [][2]int{}, true},
		{"siklus di komponen lain", 4, [][2]int{{1, 0}, {2, 3}, {3, 2}}, false},
		{"pasangan duplikat", 2, [][2]int{{1, 0}, {1, 0}}, true},
		{"prasyarat pada diri sendiri", 1, [][2]int{{0, 0}}, false},
		{"dua cabang bertemu tanpa siklus", 4, [][2]int{{3, 2}, {2, 0}, {3, 1}, {1, 0}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := slices.Clone(tt.prerequisites)
				assertEqual(t, CanFinish(tt.numCourses, tt.prerequisites), tt.want)
				if !slices.Equal(tt.prerequisites, before) {
					t.Errorf("prerequisites berubah: %v, semula %v", tt.prerequisites, before)
				}
			})
		})
	}
}

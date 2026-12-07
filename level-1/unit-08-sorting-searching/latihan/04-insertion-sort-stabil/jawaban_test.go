package main

import (
	"slices"
	"testing"
)

func TestInsertionSort(t *testing.T) {
	tests := []struct {
		name  string
		items []Item
		want  []Item
	}{
		{"stabil", []Item{{2, "A"}, {1, "B"}, {2, "C"}}, []Item{{1, "B"}, {2, "A"}, {2, "C"}}},
		{"nil", nil, []Item{}},
		{"kosong", []Item{}, []Item{}},
		{"terurut id bukan alfabet", []Item{{1, "Z"}, {1, "A"}, {2, "B"}}, []Item{{1, "Z"}, {1, "A"}, {2, "B"}}},
		{"terbalik negatif", []Item{{2, "A"}, {0, "B"}, {-1, "C"}}, []Item{{-1, "C"}, {0, "B"}, {2, "A"}}},
		{"satu", []Item{{0, "A"}}, []Item{{0, "A"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				before := append([]Item(nil), tt.items...)
				got := InsertionSort(tt.items)
				if !slices.Equal(got, tt.want) {
					t.Errorf("hasil = %v, ingin %v", got, tt.want)
				}
				if !slices.Equal(tt.items, before) {
					t.Errorf("input berubah: %v, semula %v", tt.items, before)
				}
				if len(got) > 0 {
					got[0] = Item{Key: 1001, ID: "diubah"}
					if !slices.Equal(tt.items, before) {
						t.Errorf("hasil berbagi backing array dengan input: %v, semula %v", tt.items, before)
					}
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

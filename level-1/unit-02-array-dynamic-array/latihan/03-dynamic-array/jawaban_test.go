package main

import "testing"

func TestDynamicArray(t *testing.T) {
	type getCase struct {
		index, want int
		ok          bool
	}
	cases := []struct {
		name    string
		values  []int
		lengths []int
		caps    []int
		gets    []getCase
	}{
		{
			name: "constructor_kosong",
			gets: []getCase{{0, 0, false}, {-1, 0, false}},
		},
		{
			name:    "langkah_contoh",
			values:  []int{10, 20, 30},
			lengths: []int{1, 2, 3},
			caps:    []int{1, 2, 4},
			gets:    []getCase{{0, 10, true}, {1, 20, true}, {2, 30, true}},
		},
		{
			name:    "penuh_lalu_tumbuh_ke_delapan",
			values:  []int{8, -3, 6, 6, 2},
			lengths: []int{1, 2, 3, 4, 5},
			caps:    []int{1, 2, 4, 4, 8},
			gets:    []getCase{{0, 8, true}, {1, -3, true}, {2, 6, true}, {3, 6, true}, {4, 2, true}},
		},
		{
			name:    "nol_valid_dan_slot_kosong_invalid",
			values:  []int{2, -1, 0},
			lengths: []int{1, 2, 3},
			caps:    []int{1, 2, 4},
			gets:    []getCase{{2, 0, true}, {-1, 0, false}, {3, 0, false}, {4, 0, false}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				a := NewDynamicArray()
				assertEqual(t, "Len awal", a.Len(), 0)
				assertEqual(t, "Cap awal", a.Cap(), 1)
				for i, value := range tc.values {
					a.Append(value)
					if got := a.Len(); got != tc.lengths[i] {
						t.Fatalf("setelah append ke-%d: Len() = %d; ingin %d", i+1, got, tc.lengths[i])
					}
					if got := a.Cap(); got != tc.caps[i] {
						t.Fatalf("setelah append ke-%d: Cap() = %d; ingin %d", i+1, got, tc.caps[i])
					}
				}
				for _, check := range tc.gets {
					got, ok := a.Get(check.index)
					if got != check.want || ok != check.ok {
						t.Fatalf("Get(%d) = (%d, %t); ingin (%d, %t)", check.index, got, ok, check.want, check.ok)
					}
				}
			})
		})
	}
}

func assertEqual[T comparable](t *testing.T, label string, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %v; ingin %v", label, got, want)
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

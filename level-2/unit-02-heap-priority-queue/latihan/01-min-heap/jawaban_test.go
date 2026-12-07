package main

import "testing"

func TestMinHeap(t *testing.T) {
	type result struct {
		value int
		ok    bool
	}
	type step struct {
		op      string
		value   int
		want    result
		wantLen int
	}
	tests := []struct {
		name  string
		steps []step
	}{
		{
			name: "ambil minimum sampai kosong",
			steps: []step{
				{op: "push", value: 5, wantLen: 1},
				{op: "push", value: 2, wantLen: 2},
				{op: "push", value: 8, wantLen: 3},
				{op: "push", value: 1, wantLen: 4},
				{op: "pop", want: result{1, true}, wantLen: 3},
				{op: "pop", want: result{2, true}, wantLen: 2},
				{op: "pop", want: result{5, true}, wantLen: 1},
				{op: "pop", want: result{8, true}},
				{op: "pop"},
			},
		},
		{
			name: "heap kosong",
			steps: []step{
				{op: "peek"},
				{op: "pop"},
				{op: "peek"},
			},
		},
		{
			name: "duplikat negatif dan minimum nol",
			steps: []step{
				{op: "push", value: -2, wantLen: 1},
				{op: "push", value: -2, wantLen: 2},
				{op: "push", value: 0, wantLen: 3},
				{op: "pop", want: result{-2, true}, wantLen: 2},
				{op: "pop", want: result{-2, true}, wantLen: 1},
				{op: "peek", want: result{0, true}, wantLen: 1},
				{op: "pop", want: result{0, true}},
			},
		},
		{
			name: "berselang-seling peek dan isi ulang",
			steps: []step{
				{op: "push", value: 4, wantLen: 1},
				{op: "push", value: 1, wantLen: 2},
				{op: "pop", want: result{1, true}, wantLen: 1},
				{op: "push", value: 2, wantLen: 2},
				{op: "peek", want: result{2, true}, wantLen: 2},
				{op: "peek", want: result{2, true}, wantLen: 2},
				{op: "pop", want: result{2, true}, wantLen: 1},
				{op: "pop", want: result{4, true}},
				{op: "push", value: 3, wantLen: 1},
				{op: "pop", want: result{3, true}},
			},
		},
		{
			name: "sift-down melewati anak kanan dan dua tingkat",
			steps: []step{
				{op: "push", value: 1, wantLen: 1},
				{op: "push", value: 3, wantLen: 2},
				{op: "push", value: 2, wantLen: 3},
				{op: "push", value: 7, wantLen: 4},
				{op: "push", value: 8, wantLen: 5},
				{op: "push", value: 4, wantLen: 6},
				{op: "push", value: 9, wantLen: 7},
				{op: "pop", want: result{1, true}, wantLen: 6},
				{op: "pop", want: result{2, true}, wantLen: 5},
				{op: "pop", want: result{3, true}, wantLen: 4},
				{op: "pop", want: result{4, true}, wantLen: 3},
				{op: "pop", want: result{7, true}, wantLen: 2},
				{op: "pop", want: result{8, true}, wantLen: 1},
				{op: "pop", want: result{9, true}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				var h MinHeap
				for i, st := range tt.steps {
					t.Logf("langkah %d: %s", i+1, st.op)
					switch st.op {
					case "push":
						h.Push(st.value)
					case "peek":
						value, ok := h.Peek()
						assertEqual(t, result{value, ok}, st.want)
					case "pop":
						value, ok := h.Pop()
						assertEqual(t, result{value, ok}, st.want)
					}
					assertEqual(t, h.Len(), st.wantLen)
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

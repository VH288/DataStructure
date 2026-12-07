package main

import "testing"

func TestStack(t *testing.T) {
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
			name: "LIFO dan peek",
			steps: []step{
				{op: "push", value: 10, wantLen: 1},
				{op: "push", value: 20, wantLen: 2},
				{op: "peek", want: result{20, true}, wantLen: 2},
				{op: "pop", want: result{20, true}, wantLen: 1},
				{op: "pop", want: result{10, true}},
				{op: "pop"},
			},
		},
		{
			name: "stack kosong",
			steps: []step{
				{op: "len"},
				{op: "peek"},
				{op: "pop"},
				{op: "peek"},
			},
		},
		{
			name: "isi ulang dengan nol",
			steps: []step{
				{op: "push", value: -7, wantLen: 1},
				{op: "pop", want: result{-7, true}},
				{op: "push", value: 0, wantLen: 1},
				{op: "peek", want: result{0, true}, wantLen: 1},
				{op: "pop", want: result{0, true}},
				{op: "peek"},
			},
		},
		{
			name: "operasi berselang-seling",
			steps: []step{
				{op: "push", value: 1, wantLen: 1},
				{op: "push", value: 2, wantLen: 2},
				{op: "pop", want: result{2, true}, wantLen: 1},
				{op: "push", value: 3, wantLen: 2},
				{op: "peek", want: result{3, true}, wantLen: 2},
				{op: "peek", want: result{3, true}, wantLen: 2},
				{op: "pop", want: result{3, true}, wantLen: 1},
				{op: "pop", want: result{1, true}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				var s Stack
				for i, st := range tt.steps {
					t.Logf("langkah %d: %s", i+1, st.op)
					switch st.op {
					case "push":
						s.Push(st.value)
					case "peek":
						value, ok := s.Peek()
						assertEqual(t, result{value, ok}, st.want)
					case "pop":
						value, ok := s.Pop()
						assertEqual(t, result{value, ok}, st.want)
					}
					assertEqual(t, s.Len(), st.wantLen)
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

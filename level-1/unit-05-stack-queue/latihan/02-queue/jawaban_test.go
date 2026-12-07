package main

import "testing"

func TestQueue(t *testing.T) {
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
			name: "FIFO",
			steps: []step{
				{op: "enqueue", value: 10, wantLen: 1},
				{op: "enqueue", value: 20, wantLen: 2},
				{op: "dequeue", want: result{10, true}, wantLen: 1},
				{op: "dequeue", want: result{20, true}},
				{op: "dequeue"},
			},
		},
		{
			name: "queue kosong",
			steps: []step{
				{op: "len"},
				{op: "dequeue"},
				{op: "dequeue"},
			},
		},
		{
			name: "isi ulang dengan nol",
			steps: []step{
				{op: "enqueue", value: -10, wantLen: 1},
				{op: "dequeue", want: result{-10, true}},
				{op: "dequeue"},
				{op: "enqueue", value: 0, wantLen: 1},
				{op: "enqueue", value: 9, wantLen: 2},
				{op: "dequeue", want: result{0, true}, wantLen: 1},
				{op: "dequeue", want: result{9, true}},
			},
		},
		{
			name: "berselang-seling tanpa kosong sebelum pengurasan",
			steps: []step{
				{op: "enqueue", value: 10, wantLen: 1},
				{op: "enqueue", value: 20, wantLen: 2},
				{op: "enqueue", value: 30, wantLen: 3},
				{op: "enqueue", value: 40, wantLen: 4},
				{op: "dequeue", want: result{10, true}, wantLen: 3},
				{op: "dequeue", want: result{20, true}, wantLen: 2},
				{op: "enqueue", value: 50, wantLen: 3},
				{op: "dequeue", want: result{30, true}, wantLen: 2},
				{op: "enqueue", value: 60, wantLen: 3},
				{op: "dequeue", want: result{40, true}, wantLen: 2},
				{op: "dequeue", want: result{50, true}, wantLen: 1},
				{op: "dequeue", want: result{60, true}},
				{op: "dequeue"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				var q Queue
				for i, st := range tt.steps {
					t.Logf("langkah %d: %s", i+1, st.op)
					switch st.op {
					case "enqueue":
						q.Enqueue(st.value)
					case "dequeue":
						value, ok := q.Dequeue()
						assertEqual(t, result{value, ok}, st.want)
					}
					assertEqual(t, q.Len(), st.wantLen)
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

package main

import (
	"strings"
	"testing"
)

func TestCountRunes(t *testing.T) {
	cases := []struct {
		name string
		s    string
		want int
	}{
		{name: "campuran", s: "Go😊", want: 3},
		{name: "kosong", s: "", want: 0},
		{name: "ASCII", s: "Go", want: 2},
		{name: "multibyte", s: "你好", want: 2},
		{name: "tanda_gabungan", s: "e\u0301", want: 2},
		{name: "batas_1000_rune", s: strings.Repeat("😊", 1_000), want: 1000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, CountRunes(tc.s), tc.want)
			})
		})
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("hasil = %#v; ingin %#v", got, want)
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

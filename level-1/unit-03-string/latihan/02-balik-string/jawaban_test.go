package main

import (
	"strings"
	"testing"
)

func TestReverse(t *testing.T) {
	cases := []struct {
		name string
		s    string
		want string
	}{
		{name: "campuran", s: "Go😊", want: "😊oG"},
		{name: "kosong", s: "", want: ""},
		{name: "satu_rune", s: "界", want: "界"},
		{name: "spasi", s: " ab ", want: " ba "},
		{name: "multibyte", s: "你好", want: "好你"},
		{name: "tanda_gabungan", s: "e\u0301", want: "\u0301e"},
		{name: "batas_1000_rune", s: strings.Repeat("😊", 999) + "a", want: "a" + strings.Repeat("😊", 999)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, Reverse(tc.s), tc.want)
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

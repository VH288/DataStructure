package main

import (
	"strings"
	"testing"
)

func TestLongestPalindrome(t *testing.T) {
	cases := []struct {
		name string
		s    string
		want string
	}{
		{name: "seri_pilih_awal", s: "babad", want: "bab"},
		{name: "pusat_genap", s: "cbbd", want: "bb"},
		{name: "ganjil_unicode", s: "😊a😊", want: "😊a😊"},
		{name: "kosong", s: "", want: ""},
		{name: "peka_kapital", s: "Aa", want: "A"},
		{name: "panjang_dihitung_dalam_rune", s: "ab😊", want: "a"},
		{name: "genap_di_tepi", s: "a界界a", want: "a界界a"},
		{name: "tidak_normalisasi", s: "ée\u0301", want: "é"},
		{name: "batas_200_rune", s: strings.Repeat("abc", 66) + "😊😊", want: "😊😊"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, LongestPalindrome(tc.s), tc.want)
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

package main

import "testing"

func TestIsBalanced(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"bersarang tiga jenis", "{[()]}", true},
		{"urutan salah walau jumlah cocok", "([)]", false},
		{"ekspresi", "a+(b)", true},
		{"kosong", "", true},
		{"penutup mendahului pembuka", ")(", false},
		{"pembuka tersisa setelah pasangan valid", "[()", false},
		{"tipe berbeda", "(]", false},
		{"pasangan berurutan dengan rune lain", "(😊) [界]{}", true},
		{"tanpa kurung", "Go 😊", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				assertEqual(t, IsBalanced(tt.s), tt.want)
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

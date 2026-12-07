package main

import (
	"slices"
	"testing"
)

func TestGenerateParentheses(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want []string
	}{
		{"dua pasang", 2, []string{"(())", "()()"}},
		{"nol pasang tetap satu susunan", 0, []string{""}},
		{"satu pasang", 1, []string{"()"}},
		{"tiga pasang terurut", 3, []string{"((()))", "(()())", "(())()", "()(())", "()()()"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runCase(t, func() {
				if got := GenerateParentheses(tt.n); !slices.Equal(got, tt.want) {
					t.Fatalf("hasil = %q, ingin %q", got, tt.want)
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

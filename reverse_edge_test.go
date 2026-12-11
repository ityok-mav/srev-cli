package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunEmptyStdin(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run(nil, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if out.String() != "\n" {
		t.Fatalf("out = %q, want a bare newline", out.String())
	}
}

func TestWordCount(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"alpha", 1},
		{"alpha beta", 2},
		{"  alpha   beta  ", 2},
	}
	for _, tc := range cases {
		if got := WordCount(tc.in); got != tc.want {
			t.Fatalf("WordCount(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

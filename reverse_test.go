package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestReverseRunes(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"ascii", "abc", "cba"},
		{"single", "a", "a"},
		{"palindrome", "level", "level"},
		{"multibyte", "h\u00e9llo", "oll\u00e9h"},
		{"mixed", "a\u00e9\u65e5", "\u65e5\u00e9a"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ReverseRunes(tc.in); got != tc.want {
				t.Fatalf("ReverseRunes(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestReverseWords(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"single", "alpha", "alpha"},
		{"two", "alpha beta", "beta alpha"},
		{"padded", "  alpha   beta  ", "beta alpha"},
		{"three", "one two three", "three two one"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ReverseWords(tc.in); got != tc.want {
				t.Fatalf("ReverseWords(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestApply(t *testing.T) {
	cases := []struct {
		name    string
		mode    string
		in      string
		want    string
		wantErr error
	}{
		{"runes", "runes", "ab", "ba", nil},
		{"words", "words", "ab cd", "cd ab", nil},
		{"empty runes", "runes", "", "", nil},
		{"unknown", "bytes", "ab", "", ErrUnknownMode},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Apply(tc.mode, tc.in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Apply(%q, %q) error = %v, want %v", tc.mode, tc.in, err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("Apply(%q, %q) = %q, want %q", tc.mode, tc.in, got, tc.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		stdin    string
		wantOut  string
		wantCode int
	}{
		{"args runes", []string{"abc"}, "", "cba\n", 0},
		{"args words", []string{"--mode", "words", "a", "b"}, "", "b a\n", 0},
		{"stdin runes", nil, "abc\n", "cba\n", 0},
		{"empty input", nil, "", "\n", 0},
		{"unknown mode", []string{"--mode", "bytes", "abc"}, "", "", 2},
		{"version", []string{"--version"}, "", version + "\n", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run(tc.args, strings.NewReader(tc.stdin), &out, &errOut)
			if code != tc.wantCode {
				t.Fatalf("run(%v) code = %d, want %d", tc.args, code, tc.wantCode)
			}
			if out.String() != tc.wantOut {
				t.Fatalf("run(%v) out = %q, want %q", tc.args, out.String(), tc.wantOut)
			}
		})
	}
}

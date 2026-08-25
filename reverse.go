package main

import (
	"errors"
	"strings"
)

// ErrUnknownMode is returned when the requested mode is not supported.
var ErrUnknownMode = errors.New("unknown mode")

// ReverseRunes returns s with its runes in reverse order.
func ReverseRunes(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// Apply dispatches on mode and returns the reversed string.
func Apply(mode, s string) (string, error) {
	switch mode {
	case "runes":
		return ReverseRunes(s), nil
	default:
		return "", ErrUnknownMode
	}
}

// WordCount reports how many whitespace-separated words s contains.
func WordCount(s string) int {
	return len(strings.Fields(s))
}

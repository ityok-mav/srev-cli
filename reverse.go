package main

import (
	"errors"
	"strings"
)

// ErrUnknownMode is returned when the requested mode is not supported.
var ErrUnknownMode = errors.New("unknown mode")

// ReverseRunes returns s with its runes in reverse order. Working on runes
// rather than bytes keeps multi-byte characters intact.
func ReverseRunes(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// ReverseWords reverses the order of whitespace-separated words. Each word is
// kept intact and the result is joined with single spaces.
func ReverseWords(s string) string {
	words := strings.Fields(s)
	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}
	return strings.Join(words, " ")
}

// Apply dispatches on mode and returns the reversed string.
func Apply(mode, s string) (string, error) {
	switch mode {
	case "runes":
		return ReverseRunes(s), nil
	case "words":
		return ReverseWords(s), nil
	default:
		return "", ErrUnknownMode
	}
}

// WordCount reports how many words s contains under the same splitting rules
// used by ReverseWords.
func WordCount(s string) int {
	return len(strings.Fields(s))
}

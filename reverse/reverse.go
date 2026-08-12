// Package reverse provides rune-aware, word-aware, and line-aware reversal
// helpers used by the srev command.
package reverse

import (
	"errors"
	"strings"
)

// Mode names one reversal unit understood by the CLI.
type Mode string

const (
	// ModeRunes reverses the input one Unicode code point at a time.
	ModeRunes Mode = "runes"
	// ModeWords reverses the order of whitespace-separated fields.
	ModeWords Mode = "words"
	// ModeLines reverses the order of whole lines.
	ModeLines Mode = "lines"
)

// ErrUnknownMode is returned by ParseMode when the label is not recognised.
var ErrUnknownMode = errors.New("unknown mode")

// ParseMode maps a user-supplied label onto a Mode. An empty label selects
// ModeRunes; matching is case-insensitive and ignores surrounding spaces.
func ParseMode(label string) (Mode, error) {
	switch Mode(strings.ToLower(strings.TrimSpace(label))) {
	case "", ModeRunes:
		return ModeRunes, nil
	case ModeWords:
		return ModeWords, nil
	case ModeLines:
		return ModeLines, nil
	default:
		return "", ErrUnknownMode
	}
}

// Runes returns s with its code points in reverse order. Bytes that do not
// form valid UTF-8 decode to U+FFFD, mirroring a range over the string.
func Runes(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// Words returns the whitespace-separated fields of s in reverse order, joined
// by a single space. Runs of whitespace collapse, and empty input yields an
// empty string.
func Words(s string) string {
	fields := strings.Fields(s)
	for i, j := 0, len(fields)-1; i < j; i, j = i+1, j-1 {
		fields[i], fields[j] = fields[j], fields[i]
	}
	return strings.Join(fields, " ")
}

// Lines returns a new slice holding lines in reverse order. The input slice is
// left untouched.
func Lines(lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[len(lines)-1-i] = line
	}
	return out
}

// CountRunes reports how many code points s contains.
func CountRunes(s string) int {
	return len([]rune(s))
}

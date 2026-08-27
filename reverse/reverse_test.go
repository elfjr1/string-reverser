package reverse

import (
	"errors"
	"testing"
)

func TestRunes(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"a", "a"},
		{"abc", "cba"},
		{"héllo", "olléh"},
		{"日本語", "語本日"},
		{"a b", "b a"},
	}
	for _, tc := range cases {
		if got := Runes(tc.in); got != tc.want {
			t.Errorf("Runes(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestRunesTwiceIsIdentity(t *testing.T) {
	for _, in := range []string{"", "héllo wörld", "日本語 text"} {
		if got := Runes(Runes(in)); got != in {
			t.Errorf("Runes(Runes(%q)) = %q, want the original", in, got)
		}
	}
}

func TestWords(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"solo", "solo"},
		{"one two three", "three two one"},
		{"  spaced   out  ", "out spaced"},
		{"alpha-beta gamma", "gamma alpha-beta"},
	}
	for _, tc := range cases {
		if got := Words(tc.in); got != tc.want {
			t.Errorf("Words(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLines(t *testing.T) {
	in := []string{"first", "second", "third"}
	got := Lines(in)
	want := []string{"third", "second", "first"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Lines index %d = %q, want %q", i, got[i], want[i])
		}
	}
	if in[0] != "first" {
		t.Fatalf("input slice was modified: %v", in)
	}
}

func TestParseMode(t *testing.T) {
	cases := []struct {
		in   string
		want Mode
	}{
		{"", ModeRunes},
		{"runes", ModeRunes},
		{" Words ", ModeWords},
		{"LINES", ModeLines},
	}
	for _, tc := range cases {
		got, err := ParseMode(tc.in)
		if err != nil {
			t.Fatalf("ParseMode(%q) returned %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("ParseMode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if _, err := ParseMode("bogus"); !errors.Is(err, ErrUnknownMode) {
		t.Fatalf("ParseMode(bogus) error = %v, want ErrUnknownMode", err)
	}
}

func TestCountRunes(t *testing.T) {
	if got := CountRunes("héllo"); got != 5 {
		t.Errorf("CountRunes(héllo) = %d, want 5", got)
	}
	if got := CountRunes(""); got != 0 {
		t.Errorf("CountRunes(empty) = %d, want 0", got)
	}
}

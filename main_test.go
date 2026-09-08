package main

import (
	"bytes"
	"strings"
	"testing"
)

func exec(t *testing.T, args []string, stdin string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, strings.NewReader(stdin), &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

func TestRunWordsFromArgs(t *testing.T) {
	out, _, code := exec(t, []string{"--mode", "words", "one", "two", "three"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if want := "three two one\n"; out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
}

func TestRunModeFlagAfterArgs(t *testing.T) {
	out, _, code := exec(t, []string{"one", "two", "--mode", "words"}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if want := "two one\n"; out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
}

func TestRunRunesFromStdin(t *testing.T) {
	out, _, code := exec(t, nil, "abc\ndef\n")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if want := "fed cba\n"; out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
}

func TestRunLinesFromStdin(t *testing.T) {
	out, _, code := exec(t, []string{"--mode", "lines"}, "first\nsecond\n")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if want := "second\nfirst\n"; out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
}

func TestRunUnknownMode(t *testing.T) {
	out, errOut, code := exec(t, []string{"--mode", "bogus", "x"}, "")
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty", out)
	}
	if !strings.Contains(errOut, "unknown mode") {
		t.Fatalf("stderr = %q, want it to mention unknown mode", errOut)
	}
}

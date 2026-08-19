// Command srev reverses runes, words, or lines read from arguments or stdin.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/elfjr1/string-reverser/reverse"
)

// maxTokenBytes lifts the scanner limit above bufio.MaxScanTokenSize so that
// long single-line inputs are still accepted.
const maxTokenBytes = 1 << 20

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("srev", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rawMode := fs.String("mode", "runes", "reversal unit: runes, words, lines")
	if err := fs.Parse(hoistFlags(args)); err != nil {
		return 2
	}
	mode, err := reverse.ParseMode(*rawMode)
	if err != nil {
		fmt.Fprintf(stderr, "srev: %v: %q\n", err, *rawMode)
		return 2
	}
	if fs.NArg() > 0 {
		return emit(mode, strings.Join(fs.Args(), " "), stdout)
	}
	return scan(mode, stdin, stdout, stderr)
}

// hoistFlags moves mode flags ahead of positional text so that both
// "srev --mode words a b" and "srev a b --mode words" parse the same way.
func hoistFlags(args []string) []string {
	flags := make([]string, 0, len(args))
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--mode" || arg == "-mode":
			if i+1 < len(args) {
				flags = append(flags, arg, args[i+1])
				i++
			}
		case strings.HasPrefix(arg, "--mode=") || strings.HasPrefix(arg, "-mode="):
			flags = append(flags, arg)
		default:
			rest = append(rest, arg)
		}
	}
	return append(flags, rest...)
}

// emit reverses one already-collected string and writes the result.
func emit(mode reverse.Mode, text string, stdout io.Writer) int {
	switch mode {
	case reverse.ModeWords:
		fmt.Fprintln(stdout, reverse.Words(text))
	case reverse.ModeLines:
		for _, line := range reverse.Lines(strings.Split(text, "\n")) {
			fmt.Fprintln(stdout, line)
		}
	default:
		fmt.Fprintln(stdout, reverse.Runes(text))
	}
	return 0
}

// scan drains stdin with a sized scanner, then applies the selected mode.
func scan(mode reverse.Mode, stdin io.Reader, stdout, stderr io.Writer) int {
	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), maxTokenBytes)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(stderr, "srev: read input: %v\n", err)
		return 1
	}
	if len(lines) == 0 {
		return 0
	}
	if mode == reverse.ModeLines {
		for _, line := range reverse.Lines(lines) {
			fmt.Fprintln(stdout, line)
		}
		return 0
	}
	return emit(mode, strings.Join(lines, " "), stdout)
}

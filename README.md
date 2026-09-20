# string-reverser

`srev` reverses a string in one of three units: Unicode code points (the
default), whitespace-separated words, or whole lines. Text arrives on the
command line or on standard input, and each result is written to standard
output as its own line.

## Quick start

go build -o srev .

$ ./srev héllo
olléh

$ ./srev alpha beta gamma --mode words
gamma beta alpha

$ printf 'first\nsecond\n' | ./srev --mode lines
second
first

Flags may appear before or after the positional text, so `srev alpha-beta
--mode words` behaves the same as `srev --mode words alpha-beta`.

## How it works

`reverse.Runes` copies the input into a `[]rune`, swaps elements from the
outside in, and converts back, so multi-byte characters stay intact.
`reverse.Words` splits with `strings.Fields`, reverses the slice, and joins
with single spaces. `reverse.Lines` writes the slice back to front without
touching the contents of each line.

Standard input is drained by a `bufio.Scanner` whose buffer is raised to
1 MiB, above the default 64 KiB token limit. For the `runes` and `words`
modes the scanned lines are joined with single spaces before reversal, while
`lines` mode keeps them separate.

## Modes

| Mode  | Unit               | Input                     | Output         |
|-------|--------------------|---------------------------|----------------|
| runes | Unicode code point | `srev héllo`              | `olléh`        |
| words | whitespace fields  | `srev a b c --mode words` | `c b a`        |
| lines | whole lines        | two stdin lines           | reversed order |

Mode labels are case-insensitive and ignore surrounding spaces.

## Exit codes

- `0` success, including empty input
- `1` read error while scanning standard input
- `2` bad flag or unknown mode

## Project layout

- `main.go` flag hoisting, scanner loop, output wiring
- `reverse/reverse.go` pure reversal helpers and mode parsing
- `reverse/reverse_test.go` table tests for the helpers
- `main_test.go` CLI tests driving `run` with in-memory buffers

## Development

go vet ./...
go test ./...

A local checkout is available with
`git clone https://github.com/elfjr1/string-reverser`.

## Limitations

Words mode collapses original whitespace, so three spaces become one. Runes
mode reverses code points rather than grapheme clusters, so a base letter and
its combining accent trade places. Lines mode buffers the whole stream before
writing anything.

## License

MIT, see LICENSE.

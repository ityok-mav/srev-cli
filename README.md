# srev-cli

Reverses runes or words in a string. The mode is picked at the command line and
the tool builds against the Go standard library only: no cgo, no external
modules, no generated code.

## Quick start

```
go build -o srev .
./srev alpha beta gamma --mode words
```

```
gamma beta alpha
```

Single tokens show rune order, which matters for multi-byte text:

```
./srev "h\u00e9llo" --mode runes
```

```
oll\u00e9h
```

## Flags

| Flag | Type | Default | Meaning |
| --- | --- | --- | --- |
| `--mode` | string | `runes` | `runes` reverses runes, `words` reverses whitespace-separated words |
| `--sep` | string | `" "` | Joins positional arguments before reversing |
| `--version` | bool | `false` | Prints the version and exits |

Positional arguments are joined with `--sep`. With no positional arguments the
program reads standard input and drops one trailing newline.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Reversal printed |
| 1 | Standard input could not be read |
| 2 | Bad flag or unknown `--mode` value |

## Sample session

```
$ printf 'one   two\n' | ./srev --mode words
two one
$ ./srev --mode runes "a\u00e9\u65e5"
\u65e5\u00e9a
```

Word mode splits with `strings.Fields`, so repeated whitespace collapses to one
space in the output.

## Notes

- Rune mode indexes a `[]rune`; byte order is never touched directly.
- Word mode reorders tokens, it does not test for palindromes.
- Empty input prints an empty line and exits 0.

## Tests

```
go test ./...
```

`reverse_test.go` is table-driven: each mode, the dispatcher, and the CLI
wrapper get their own case table.

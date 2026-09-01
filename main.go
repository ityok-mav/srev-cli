package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const version = "0.1.0"

// run wires flags, positional arguments and stdin together so the behaviour
// can be exercised from tests without spawning a process.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("srev", flag.ContinueOnError)
	fs.SetOutput(stderr)

	mode := fs.String("mode", "runes", "reverse mode: runes or words")
	sep := fs.String("sep", " ", "separator used to join positional arguments")
	showVersion := fs.Bool("version", false, "print version and exit")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, version)
		return 0
	}

	input := strings.Join(fs.Args(), *sep)
	if input == "" {
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintln(stderr, "srev:", err)
			return 1
		}
		input = strings.TrimRight(string(data), "\n")
	}

	out, err := Apply(*mode, input)
	if err != nil {
		fmt.Fprintln(stderr, "srev:", err)
		return 2
	}
	fmt.Fprintln(stdout, out)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

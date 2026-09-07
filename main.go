package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ladik-karmalita/jcanon-cli/canon"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("jcanon", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outPath := fs.String("out", "-", "output path, or - for stdout")
	indent := fs.Int("indent", 2, "spaces per indent level")
	compact := fs.Bool("compact", false, "emit compact JSON")
	check := fs.Bool("check", false, "exit 1 if input is not canonical")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: jcanon [flags] [input.json]")
		fmt.Fprintln(stderr)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "jcanon: expected at most one input file")
		return 2
	}
	if *indent < 0 {
		fmt.Fprintln(stderr, "jcanon: indent must be non-negative")
		return 2
	}

	input := "-"
	if fs.NArg() == 1 {
		input = fs.Arg(0)
	}
	data, err := readInput(input, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "jcanon: %v\n", err)
		return 2
	}
	encoded, err := canon.Canonicalize(data, canon.Options{Indent: *indent, Compact: *compact})
	if err != nil {
		fmt.Fprintf(stderr, "jcanon: %v\n", err)
		return 2
	}
	if *check {
		if bytes.Equal(bytes.TrimRight(data, "\n"), bytes.TrimRight(encoded, "\n")) {
			return 0
		}
		return 1
	}
	if err := writeOutput(*outPath, encoded, stdout); err != nil {
		fmt.Fprintf(stderr, "jcanon: %v\n", err)
		return 2
	}
	return 0
}

func readInput(path string, stdin io.Reader) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(path)
}

func writeOutput(path string, data []byte, stdout io.Writer) error {
	if path == "-" {
		_, err := stdout.Write(data)
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

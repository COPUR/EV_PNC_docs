package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/COPUR/EV_PNC_docs/tools/internal/eventflow"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var strict bool
	// Support flags both before and after positional path
	fs := flag.NewFlagSet("eventflow-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.BoolVar(&strict, "strict", false, "treat warnings as errors")

	var positional []string
	var flagArgs []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
		} else {
			positional = append(positional, a)
		}
	}
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}

	if len(positional) == 0 {
		fmt.Fprintln(stderr, "usage: eventflow-check <topics.csv> [--strict]")
		return 2
	}
	res, err := eventflow.ValidateFile(positional[0])
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	for _, w := range res.Warnings {
		fmt.Fprintf(stderr, "WARN: %s\n", w)
	}
	for _, e := range res.Errors {
		fmt.Fprintf(stderr, "ERROR: %s\n", e)
	}
	fmt.Fprintf(stdout, "eventflow-check: %d topics, %d warnings, %d errors\n", len(res.Rows), len(res.Warnings), len(res.Errors))
	if len(res.Errors) > 0 || (strict && len(res.Warnings) > 0) {
		return 1
	}
	return 0
}

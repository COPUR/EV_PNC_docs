package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/COPUR/EV_PNC_docs/tools/internal/eventflow"
)

func main() {
	var strict bool
	// Support flags both before and after positional path
	fs := flag.NewFlagSet("eventflow-check", flag.ExitOnError)
	fs.BoolVar(&strict, "strict", false, "treat warnings as errors")

	var positional []string
	var flagArgs []string
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
		} else {
			positional = append(positional, a)
		}
	}
	_ = fs.Parse(flagArgs)

	if len(positional) == 0 {
		fmt.Fprintln(os.Stderr, "usage: eventflow-check <topics.csv> [--strict]")
		os.Exit(2)
	}
	res, err := eventflow.ValidateFile(positional[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	for _, w := range res.Warnings {
		fmt.Fprintf(os.Stderr, "WARN: %s\n", w)
	}
	for _, e := range res.Errors {
		fmt.Fprintf(os.Stderr, "ERROR: %s\n", e)
	}
	fmt.Printf("eventflow-check: %d topics, %d warnings, %d errors\n", len(res.Rows), len(res.Warnings), len(res.Errors))
	if len(res.Errors) > 0 || (strict && len(res.Warnings) > 0) {
		os.Exit(1)
	}
}

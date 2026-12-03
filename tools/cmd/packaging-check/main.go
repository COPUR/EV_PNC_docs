package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/COPUR/EV_PNC_docs/tools/internal/packaging"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var strict bool
	fs := flag.NewFlagSet("packaging-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.BoolVar(&strict, "strict", false, "treat D' > 0.50 and SDP warnings as errors")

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
		fmt.Fprintln(stderr, "usage: packaging-check <components.csv> [--strict]")
		return 2
	}
	res, err := packaging.CheckFile(positional[0])
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	for _, m := range res.Metrics {
		fmt.Fprintf(stdout, "%-24s repo=%-24s Ca=%2d Ce=%2d I=%.2f A=%.2f D'=%.2f\n",
			m.Component, m.Repo, m.Ca, m.Ce, m.Instability, m.Abstractness, m.Distance)
	}
	for _, w := range res.Warnings {
		fmt.Fprintf(stderr, "WARN: %s\n", w)
	}
	for _, e := range res.Errors {
		fmt.Fprintf(stderr, "ERROR: %s\n", e)
	}
	if len(res.Errors) > 0 || (strict && len(res.Warnings) > 0) {
		return 1
	}
	return 0
}

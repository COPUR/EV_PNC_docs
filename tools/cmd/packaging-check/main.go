package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/COPUR/EV_PNC_docs/tools/internal/packaging"
)

func main() {
	var strict bool
	fs := flag.NewFlagSet("packaging-check", flag.ExitOnError)
	fs.BoolVar(&strict, "strict", false, "treat D' > 0.50 and SDP warnings as errors")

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
		fmt.Fprintln(os.Stderr, "usage: packaging-check <components.csv> [--strict]")
		os.Exit(2)
	}
	res, err := packaging.CheckFile(positional[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	for _, m := range res.Metrics {
		fmt.Printf("%-24s repo=%-24s Ca=%2d Ce=%2d I=%.2f A=%.2f D'=%.2f\n",
			m.Component, m.Repo, m.Ca, m.Ce, m.Instability, m.Abstractness, m.Distance)
	}
	for _, w := range res.Warnings {
		fmt.Fprintf(os.Stderr, "WARN: %s\n", w)
	}
	for _, e := range res.Errors {
		fmt.Fprintf(os.Stderr, "ERROR: %s\n", e)
	}
	if len(res.Errors) > 0 || (strict && len(res.Warnings) > 0) {
		os.Exit(1)
	}
}

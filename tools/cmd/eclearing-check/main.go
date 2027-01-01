package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/COPUR/EV_PNC_docs/tools/internal/eclearing"
)

var exitFunc = os.Exit

func main() {
	exitFunc(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eclearing-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 2 {
		fmt.Fprintln(stderr, "usage: eclearing-check <plt-47-eclearing-outreach-and-survey.md> <plt-47-eclearing-questions.csv>")
		return 2
	}

	res, err := eclearing.ValidateFiles(fs.Arg(0), fs.Arg(1))
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	for _, e := range res.Errors {
		fmt.Fprintf(stderr, "ERROR: %s\n", e)
	}
	if len(res.Errors) > 0 {
		return 1
	}

	fmt.Fprintf(stdout, "eclearing-check: OK (wave1_business=%d, wave2_technical=%d, phase=phase_5, gate=after_business_reply, 0 errors)\n",
		res.Wave1BusinessCount, res.Wave2TechnicalCount)
	return 0
}

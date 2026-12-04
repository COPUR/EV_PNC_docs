package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/COPUR/EV_PNC_docs/tools/internal/providerid"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var strict bool
	var requireK5 bool

	fs := flag.NewFlagSet("providerid-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.BoolVar(&strict, "strict", false, "treat warnings as errors")
	fs.BoolVar(&requireK5, "require-k5", false, "exit non-zero unless Gate K5 is ready")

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
		fmt.Fprintln(stderr, "usage: providerid-check <tr-03-evidence.csv> [--strict] [--require-k5]")
		return 2
	}

	res, err := providerid.ValidateEvidenceFile(positional[0])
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

	k5Status := "PENDING"
	if res.GateK5Ready {
		k5Status = "READY (" + providerid.TRCountryCode + "-" + res.ConfirmedPartyID + ")"
	}
	fmt.Fprintf(stdout, "providerid-check: %d checks, %d warnings, %d errors, gate_k5=%s\n",
		len(res.Rows), len(res.Warnings), len(res.Errors), k5Status)

	if len(res.Errors) > 0 || (strict && len(res.Warnings) > 0) || (requireK5 && !res.GateK5Ready) {
		return 1
	}
	return 0
}

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/COPUR/EV_PNC_docs/tools/internal/counselpkg"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var strict bool
	var requireK4 bool
	var requireAll bool

	fs := flag.NewFlagSet("counselpkg-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.BoolVar(&strict, "strict", false, "treat warnings as errors")
	fs.BoolVar(&requireK4, "require-k4", false, "exit non-zero unless Gate K4 legal evidence is ready")
	fs.BoolVar(&requireAll, "require-all", false, "exit non-zero unless all seven P0-04 topics are answered")

	var positional []string
	var flagArgs []string
	for i, a := range args {
		if a == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
		} else {
			positional = append(positional, a)
		}
	}
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}

	if len(positional) != 1 {
		fmt.Fprintln(stderr, "usage: counselpkg-check <p0-04-evidence.csv> [--strict] [--require-k4] [--require-all]")
		return 2
	}

	res, err := counselpkg.ValidateEvidenceFile(positional[0])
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

	k4Status := "PENDING"
	if res.GateK4Ready {
		k4Status = "READY (" + res.SinglePackageID + ")"
	}
	allStatus := "PENDING"
	if res.AllReady {
		allStatus = "READY (" + res.SinglePackageID + ")"
	}
	fmt.Fprintf(stdout, "counselpkg-check: %d topics, %d warnings, %d errors, gate_k4=%s, all_p0_04=%s\n",
		len(res.Rows), len(res.Warnings), len(res.Errors), k4Status, allStatus)

	if len(res.Errors) > 0 || (strict && len(res.Warnings) > 0) || (requireK4 && !res.GateK4Ready) || (requireAll && !res.AllReady) {
		return 1
	}
	return 0
}

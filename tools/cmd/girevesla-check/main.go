package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/COPUR/EV_PNC_docs/tools/internal/girevesla"
)

var exitFunc = os.Exit

func main() {
	exitFunc(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("girevesla-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 2 {
		fmt.Fprintln(stderr, "usage: girevesla-check <plt-50-gireve-sla-cover-plan-and-echx-roles.md> <plt-50-gireve-sla-gaps.csv>")
		return 2
	}

	res, err := girevesla.ValidateFiles(fs.Arg(0), fs.Arg(1))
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

	fmt.Fprintf(stdout, "girevesla-check: OK (gaps=%d, annex1=%t, annex4=%t, echx_roles=%t, 0 errors)\n",
		res.GapCount, res.HasAnnex1, res.HasAnnex4, res.HasECHXRoles)
	return 0
}

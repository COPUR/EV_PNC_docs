package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/COPUR/EV_PNC_docs/tools/internal/pr14adr"
)

var exitFunc = os.Exit

func main() {
	exitFunc(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pr14adr-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 4 {
		fmt.Fprintln(stderr, "usage: pr14adr-check <plt-57-pr14-adr-review-resolution.md> <plt-57-pr14-review-dispositions.csv> <docs/adr/index.md> <0012-runtime-and-frameworks.md>")
		return 2
	}

	res, err := pr14adr.ValidateFiles(fs.Arg(0), fs.Arg(1), fs.Arg(2), fs.Arg(3))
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

	fmt.Fprintf(stdout, "pr14adr-check: OK (items=%d, ci_reviews=%t, adr0012=%t, adr0024=%t, adr0025=%t, 0 errors)\n",
		res.ItemCount, res.HasCIReviews, res.HasADR0012, res.HasADR0024, res.HasADR0025)
	return 0
}

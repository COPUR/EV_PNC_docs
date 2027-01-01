package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/COPUR/EV_PNC_docs/tools/internal/threatmodel"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var specPath string
	var requirePOReview bool

	fs := flag.NewFlagSet("threatmodel-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&specPath, "spec", "", "optional companion Markdown STRIDE threat model specification")
	fs.BoolVar(&requirePOReview, "require-po-review", false, "exit non-zero unless all rows carry verified PO review sign-off")

	var positional []string
	var flagArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if a == "--spec" || a == "-spec" {
			flagArgs = append(flagArgs, a)
			if i+1 < len(args) {
				i++
				flagArgs = append(flagArgs, args[i])
			}
			continue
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
		fmt.Fprintln(stderr, "usage: threatmodel-check [--spec <plt-38-stride-threat-model-edge-ocpi-payments.md>] [--require-po-review] <plt-38-stride-threats.csv>")
		return 2
	}

	res, err := threatmodel.ValidateFiles(positional[0], specPath)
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

	poState := "PENDING_PO_REVIEW"
	if res.POReviewComplete {
		poState = "PO_REVIEWED"
	}
	fmt.Fprintf(stdout, "threatmodel-check: OK (%d threats validated, high_or_critical=%d, po_review=%s, 0 errors)\n",
		len(res.Rows), res.HighRiskCount, poState)

	if requirePOReview && !res.POReviewComplete {
		return 1
	}
	return 0
}

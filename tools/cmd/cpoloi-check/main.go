package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/COPUR/EV_PNC_docs/tools/internal/cpoloi"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cpoloi-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: cpoloi-check <plt-16-cpo-negotiation-one-sheet-and-loi.md>")
		return 2
	}

	res, err := cpoloi.ValidateFile(fs.Arg(0))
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

	fmt.Fprintf(stdout, "cpoloi-check: OK (accusation_audit=%t, calibrated_questions=%d, non_cash_terms=data+utilization+marketing, loi_template=%t, human_led=%t, 0 errors)\n",
		res.HasAccusationAudit, res.CalibratedQuestionCount, res.HasLOITemplate, res.HasHumanMeetingRule)
	return 0
}

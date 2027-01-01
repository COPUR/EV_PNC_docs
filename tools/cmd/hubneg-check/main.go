package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/COPUR/EV_PNC_docs/tools/internal/hubneg"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("hubneg-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: hubneg-check <plt-28-hubject-gireve-negotiation-one-sheet.md>")
		return 2
	}

	res, err := hubneg.ValidateFile(fs.Arg(0))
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

	fmt.Fprintf(stdout, "hubneg-check: OK (ackerman_65_85_95_100=%t, precise_final=%s, non_cash_terms=pilot_reference+pnc_volume+kvkk_clause+term_le_12m, accusation_audit=%t, calibrated_questions=%d, hubject_black_swans=%d, gireve_black_swans=%d, human_led=%t, 0 errors)\n",
		res.HasAckermanLadder,
		res.PreciseFinalSample,
		res.HasAccusationAudit,
		res.CalibratedQuestionCount,
		res.HubjectBlackSwanCount,
		res.GireveBlackSwanCount,
		res.HasHumanMeetingRule,
	)
	return 0
}

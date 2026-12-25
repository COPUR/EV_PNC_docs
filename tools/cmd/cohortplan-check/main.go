package main

import (
	"fmt"
	"io"
	"os"

	"github.com/COPUR/EV_PNC_docs/tools/internal/cohortplan"
)

func run(args []string, out io.Writer) int {
	if len(args) < 1 {
		fmt.Fprintln(out, "ERROR: usage: cohortplan-check <sample-size.csv> [--spec <plan.md>]")
		return 2
	}
	csvPath := args[0]
	var specPath string
	for i := 1; i < len(args); i++ {
		if args[i] == "--spec" && i+1 < len(args) {
			specPath = args[i+1]
			i++
		}
	}

	rows, err := cohortplan.LoadAndValidateCSV(csvPath)
	if err != nil {
		fmt.Fprintf(out, "ERROR: %v\n", err)
		return 1
	}
	if specPath != "" {
		if err := cohortplan.ValidateSpecMarkdown(specPath); err != nil {
			fmt.Fprintf(out, "ERROR: %v\n", err)
			return 1
		}
	}
	fmt.Fprintf(out, "cohortplan-check: OK (%d KPIs validated, 0 errors)\n", len(rows))
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}

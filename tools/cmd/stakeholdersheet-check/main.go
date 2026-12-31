package main

import (
	"fmt"
	"io"
	"os"

	"github.com/COPUR/EV_PNC_docs/tools/internal/stakeholdersheet"
)

func run(args []string, out io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(out, "ERROR: usage: stakeholdersheet-check <sheet.md>")
		return 2
	}
	res, err := stakeholdersheet.ValidateMarkdown(args[0])
	if err != nil {
		fmt.Fprintf(out, "ERROR: %v\n", err)
		return 1
	}
	fmt.Fprintf(out, "stakeholdersheet-check: OK (%d calibrated questions validated, 0 errors)\n", res.CalibratedQuestions)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}

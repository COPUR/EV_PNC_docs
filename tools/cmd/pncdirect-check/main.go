package main

import (
	"fmt"
	"io"
	"os"

	"github.com/COPUR/EV_PNC_docs/tools/internal/pncdirect"
)

func run(args []string, out io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(out, "ERROR: usage: pncdirect-check <quarterly-note.md>")
		return 2
	}
	if err := pncdirect.ValidateNote(args[0]); err != nil {
		fmt.Fprintf(out, "ERROR: %v\n", err)
		return 1
	}
	fmt.Fprintln(out, "pncdirect-check: OK (quarterly note validated, 0 errors)")
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}

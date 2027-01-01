package main

import (
	"fmt"
	"io"
	"os"

	"github.com/COPUR/EV_PNC_docs/tools/internal/trizadr"
)

func run(args []string, out io.Writer) int {
	if len(args) < 1 {
		fmt.Fprintln(out, "ERROR: usage: trizadr-check <register.csv> [--adr <adr.md>]")
		return 2
	}
	csvPath := args[0]
	var adrPath string
	for i := 1; i < len(args); i++ {
		if args[i] == "--adr" && i+1 < len(args) {
			adrPath = args[i+1]
			i++
		}
	}

	rows, err := trizadr.LoadAndValidateCSV(csvPath)
	if err != nil {
		fmt.Fprintf(out, "ERROR: %v\n", err)
		return 1
	}
	if adrPath != "" {
		if err := trizadr.ValidateADRMarkdown(adrPath); err != nil {
			fmt.Fprintf(out, "ERROR: %v\n", err)
			return 1
		}
	}
	fmt.Fprintf(out, "trizadr-check: OK (%d contradictions validated, 0 errors)\n", len(rows))
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}

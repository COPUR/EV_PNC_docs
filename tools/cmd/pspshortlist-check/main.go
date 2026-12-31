package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/COPUR/EV_PNC_docs/tools/internal/pspshortlist"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var specPath string
	fs := flag.NewFlagSet("pspshortlist-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&specPath, "spec", "", "optional companion Markdown shortlist specification")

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
		fmt.Fprintln(stderr, "usage: pspshortlist-check [--spec <plt-17-psp-preauth-capture-shortlist.md>] <plt-17-psp-comparison.csv>")
		return 2
	}

	res, err := pspshortlist.ValidateFiles(positional[0], specPath)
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

	fmt.Fprintf(stdout, "pspshortlist-check: OK (%d PSPs validated, primary=%s, fallback=%s, 0 errors)\n",
		len(res.Rows), res.PrimaryPSP, res.FallbackPSP)
	return 0
}

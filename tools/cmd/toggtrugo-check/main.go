package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/COPUR/EV_PNC_docs/tools/internal/toggtrugo"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var specPath string
	var requireK3 bool

	fs := flag.NewFlagSet("toggtrugo-check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&specPath, "spec", "", "optional companion Markdown TR-11 verification specification")
	fs.BoolVar(&requireK3, "require-k3", false, "exit non-zero unless Togg/Trugo ISO 15118-2 & Hubject PKI checks are confirmed ready for Gate K3")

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
		fmt.Fprintln(stderr, "usage: toggtrugo-check [--spec <plt-27-togg-trugo-pnc-verification.md>] [--require-k3] <plt-27-togg-trugo-pnc-evidence.csv>")
		return 2
	}

	res, err := toggtrugo.ValidateFiles(positional[0], specPath)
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

	k3State := "HOLD_NO_PILOT_PNC_PROMISE"
	if res.K3ToggTrugoPnCReady {
		k3State = "READY"
	}
	fmt.Fprintf(stdout, "toggtrugo-check: OK (%d checks validated, wmi=%s, k3_togg_trugo=%s, pilot_pnc_promise_allowed=%t, 0 errors)\n",
		len(res.Rows), toggtrugo.ToggWMI, k3State, res.PilotPnCPromiseAllowed)

	if requireK3 && !res.K3ToggTrugoPnCReady {
		return 1
	}
	return 0
}

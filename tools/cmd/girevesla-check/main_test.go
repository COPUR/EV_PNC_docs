package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGireveSLACheckCLI(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on missing args, got %d", code)
	}
	if code := run([]string{"--bad-flag"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad flag, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{filepath.Join(t.TempDir(), "missing.md"), filepath.Join(t.TempDir(), "missing.csv")}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on missing files, got %d", code)
	}

	badDoc := filepath.Join(t.TempDir(), "bad.md")
	badCSV := filepath.Join(t.TempDir(), "bad.csv")
	_ = os.WriteFile(badDoc, []byte("# Empty\n"), 0o600)
	_ = os.WriteFile(badCSV, []byte("gap_id,source_annex,epistemic_status,turkish_24x7_requirement,hub_gap,cover_plan,owner_role\n"), 0o600)
	out.Reset()
	errBuf.Reset()
	if code := run([]string{badDoc, badCSV}, &out, &errBuf); code != 1 || !strings.Contains(errBuf.String(), "ERROR:") {
		t.Fatalf("expected exit 1 with ERROR diagnostics, got %d (%s)", code, errBuf.String())
	}

	docPath := filepath.Join("..", "..", "..", "docs", "pilot", "plt-50-gireve-sla-cover-plan-and-echx-roles.md")
	csvPath := filepath.Join("..", "..", "..", "docs", "pilot", "plt-50-gireve-sla-gaps.csv")
	out.Reset()
	errBuf.Reset()
	if code := run([]string{docPath, csvPath}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "girevesla-check: OK") {
		t.Fatalf("expected exit 0 with OK summary, got %d (out=%q err=%q)", code, out.String(), errBuf.String())
	}

	origArgs := os.Args
	origExit := exitFunc
	defer func() {
		os.Args = origArgs
		exitFunc = origExit
	}()
	gotCode := -1
	exitFunc = func(code int) { gotCode = code }
	os.Args = []string{"girevesla-check", docPath, csvPath}
	main()
	if gotCode != 0 {
		t.Fatalf("main() expected exit 0, got %d", gotCode)
	}
}

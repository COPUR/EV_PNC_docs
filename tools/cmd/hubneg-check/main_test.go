package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCLIValidInvalidAndUsage(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on missing arg, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--unknown-flag"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on unknown flag, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{filepath.Join(t.TempDir(), "missing.md")}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on missing file, got %d", code)
	}

	badDoc := filepath.Join(t.TempDir(), "bad.md")
	if err := os.WriteFile(badDoc, []byte("# Incomplete\n"), 0o600); err != nil {
		t.Fatalf("write bad doc: %v", err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{badDoc}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on invalid doc, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "ERROR:") {
		t.Fatalf("expected ERROR diagnostics on stderr, got %q", errBuf.String())
	}

	repoDoc := filepath.Join("..", "..", "..", "docs", "pilot", "plt-28-hubject-gireve-negotiation-one-sheet.md")
	out.Reset()
	errBuf.Reset()
	if code := run([]string{repoDoc}, &out, &errBuf); code != 0 {
		t.Fatalf("expected exit 0 on valid repo doc, got %d (stderr=%s)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "hubneg-check: OK") {
		t.Fatalf("expected OK summary on stdout, got %q", out.String())
	}
}

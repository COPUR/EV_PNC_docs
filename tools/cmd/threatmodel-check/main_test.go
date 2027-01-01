package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestThreatModelCheckCLI(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	csvPath := filepath.Join(root, "docs", "compliance", "plt-38-stride-threats.csv")
	mdPath := filepath.Join(root, "docs", "compliance", "plt-38-stride-threat-model-edge-ocpi-payments.md")

	// 1. Happy path with --spec
	var out, errBuf bytes.Buffer
	code := run([]string{"--spec", mdPath, csvPath}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "threatmodel-check: OK") {
		t.Fatalf("unexpected stdout: %s", out.String())
	}

	// 2. --require-po-review exits 1 while PO review is pending
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--require-po-review", "--spec", mdPath, csvPath}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 when --require-po-review and pending PO sign-off, got %d", code)
	}

	// 3. Usage / invalid flag / missing file errors
	out.Reset()
	errBuf.Reset()
	if code := run(nil, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 for missing args, got %d", code)
	}
	if code := run([]string{"--unknown-flag", csvPath}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 for unknown flag, got %d", code)
	}
	if code := run([]string{"--", csvPath}, &out, &errBuf); code != 0 {
		t.Fatalf("expected exit 0 with -- separator, got %d", code)
	}
	if code := run([]string{filepath.Join(t.TempDir(), "missing.csv")}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 for missing file, got %d", code)
	}
}

package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunValidatesLiveMatrixAndSpec(t *testing.T) {
	csvPath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-19-token-policy-matrix.csv")
	specPath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-19-token-type-policy-matrix.md")

	var out bytes.Buffer
	code := run([]string{csvPath, "--spec", specPath}, &out)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d:\n%s", code, out.String())
	}
	if !strings.Contains(out.String(), "tokenpolicy-check: OK") {
		t.Fatalf("unexpected output:\n%s", out.String())
	}
}

func TestRunRejectsMissingArgsAndInvalidFile(t *testing.T) {
	var out bytes.Buffer
	if code := run(nil, &out); code == 0 {
		t.Fatalf("expected non-zero exit for missing args, got 0")
	}
	out.Reset()
	if code := run([]string{"/nonexistent/matrix.csv"}, &out); code == 0 {
		t.Fatalf("expected non-zero exit for missing file, got 0")
	}
	if !strings.Contains(out.String(), "ERROR:") {
		t.Fatalf("expected ERROR diagnostic, got:\n%s", out.String())
	}
	out.Reset()
	csvPath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-19-token-policy-matrix.csv")
	if code := run([]string{csvPath, "--spec", "/nonexistent/spec.md"}, &out); code == 0 {
		t.Fatalf("expected non-zero exit for missing spec, got 0")
	}
	if !strings.Contains(out.String(), "ERROR:") {
		t.Fatalf("expected ERROR diagnostic for missing spec, got:\n%s", out.String())
	}
}

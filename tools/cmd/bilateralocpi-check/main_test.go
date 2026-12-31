package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunValidatesLiveBilateralPlan(t *testing.T) {
	csvPath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-26-non-hub-bilateral-ocpi.csv")
	specPath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-26-non-hub-bilateral-ocpi-plan.md")

	var out bytes.Buffer
	code := run([]string{csvPath, "--spec", specPath}, &out)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d:\n%s", code, out.String())
	}
	if !strings.Contains(out.String(), "bilateralocpi-check: OK") {
		t.Fatalf("unexpected output:\n%s", out.String())
	}
}

func TestRunRejectsMissingArgsAndInvalidFiles(t *testing.T) {
	var out bytes.Buffer
	if code := run(nil, &out); code == 0 {
		t.Fatal("expected non-zero exit for missing args")
	}
	out.Reset()
	if code := run([]string{"/nonexistent/plan.csv"}, &out); code == 0 {
		t.Fatal("expected non-zero exit for missing CSV")
	}
	if !strings.Contains(out.String(), "ERROR:") {
		t.Fatalf("expected ERROR diagnostic, got:\n%s", out.String())
	}
	out.Reset()
	csvPath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-26-non-hub-bilateral-ocpi.csv")
	if code := run([]string{csvPath, "--spec", "/nonexistent/spec.md"}, &out); code == 0 {
		t.Fatal("expected non-zero exit for missing spec")
	}
}

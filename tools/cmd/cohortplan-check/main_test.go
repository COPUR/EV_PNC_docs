package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunValidatesLiveCohortPlan(t *testing.T) {
	csvPath := filepath.Join("..", "..", "..", "docs", "pilot", "plt-31-cohort-sample-size.csv")
	specPath := filepath.Join("..", "..", "..", "docs", "pilot", "plt-31-pilot-cohort-recruitment-plan.md")
	var out bytes.Buffer
	code := run([]string{csvPath, "--spec", specPath}, &out)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d:\n%s", code, out.String())
	}
	if !strings.Contains(out.String(), "cohortplan-check: OK") {
		t.Fatalf("unexpected output:\n%s", out.String())
	}
}

func TestRunRejectsInvalidArgsAndFiles(t *testing.T) {
	var out bytes.Buffer
	if code := run(nil, &out); code == 0 {
		t.Fatal("expected non-zero exit for missing args")
	}
	out.Reset()
	if code := run([]string{"/nonexistent/cohort.csv"}, &out); code == 0 {
		t.Fatal("expected non-zero exit for missing CSV")
	}
	out.Reset()
	csvPath := filepath.Join("..", "..", "..", "docs", "pilot", "plt-31-cohort-sample-size.csv")
	if code := run([]string{csvPath, "--spec", "/nonexistent/spec.md"}, &out); code == 0 {
		t.Fatal("expected non-zero exit for missing spec")
	}
}

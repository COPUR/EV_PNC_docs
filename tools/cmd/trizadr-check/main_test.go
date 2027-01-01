package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunValidatesLiveTRIZADR(t *testing.T) {
	csvPath := filepath.Join("..", "..", "..", "docs", "adr", "0025-triz-contradiction-register.csv")
	adrPath := filepath.Join("..", "..", "..", "docs", "adr", "0025-triz-architectural-contradiction-register.md")
	var out bytes.Buffer
	code := run([]string{csvPath, "--adr", adrPath}, &out)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d:\n%s", code, out.String())
	}
	if !strings.Contains(out.String(), "trizadr-check: OK") {
		t.Fatalf("unexpected output:\n%s", out.String())
	}
}

func TestRunRejectsInvalidArgsAndFiles(t *testing.T) {
	var out bytes.Buffer
	if code := run(nil, &out); code == 0 {
		t.Fatal("expected non-zero exit for missing args")
	}
	out.Reset()
	if code := run([]string{"/nonexistent/triz.csv"}, &out); code == 0 {
		t.Fatal("expected non-zero exit for missing CSV")
	}
	out.Reset()
	csvPath := filepath.Join("..", "..", "..", "docs", "adr", "0025-triz-contradiction-register.csv")
	if code := run([]string{csvPath, "--adr", "/nonexistent/adr.md"}, &out); code == 0 {
		t.Fatal("expected non-zero exit for missing ADR")
	}
}

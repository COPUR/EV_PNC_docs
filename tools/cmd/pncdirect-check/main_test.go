package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunValidatesLiveQuarterlyNote(t *testing.T) {
	notePath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-49-hubject-pnc-direct-quarterly-note.md")
	var out bytes.Buffer
	code := run([]string{notePath}, &out)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d:\n%s", code, out.String())
	}
	if !strings.Contains(out.String(), "pncdirect-check: OK") {
		t.Fatalf("unexpected output:\n%s", out.String())
	}
}

func TestRunRejectsInvalidArgsAndFile(t *testing.T) {
	var out bytes.Buffer
	if code := run(nil, &out); code == 0 {
		t.Fatal("expected non-zero exit for missing args")
	}
	out.Reset()
	if code := run([]string{"/nonexistent/note.md"}, &out); code == 0 {
		t.Fatal("expected non-zero exit for missing file")
	}
	if !strings.Contains(out.String(), "ERROR:") {
		t.Fatalf("expected ERROR diagnostic, got:\n%s", out.String())
	}
}

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunRealEvidenceCSV(t *testing.T) {
	csvPath := filepath.Join("..", "..", "..", "docs", "compliance", "tr-03-evidence.csv")

	var out, errBuf bytes.Buffer
	code := run([]string{csvPath, "--strict"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("expected exit 0 for real pending evidence register, got %d (stderr=%q)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "gate_k5=PENDING") {
		t.Fatalf("expected gate_k5=PENDING in output, got %q", out.String())
	}

	out.Reset()
	errBuf.Reset()
	code = run([]string{csvPath, "--require-k5"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected exit 1 with --require-k5 while pending, got %d", code)
	}
}

func TestRunGateK5ReadyAndStrictWarnings(t *testing.T) {
	dir := t.TempDir()
	readyPath := filepath.Join(dir, "ready.csv")
	readyCSV := strings.Join([]string{
		"check_id,criterion,authority,country_code,candidate_party_id,status,evidence_label,evidence_ref,owner,updated_date",
		"AC-1-EPDK,EPDK,EPDK,TR,EVX,confirmed,F,PO-REF-1,PO / Legal,2026-12-04",
		"AC-1-EVROAMING,EVRoaming,EVRoaming Foundation,TR,EVX,not_applicable,F,PO-REF-1,PO / Compliance,2026-12-04",
		"AC-2-HUBJECT,Hubject,Hubject,TR,EVX,confirmed,F,PO-REF-2,PO / BD,2026-12-04",
		"AC-3-GIREVE,GIREVE,GIREVE,TR,EVX,not_applicable,F,PO-REF-1,PO / BD,2026-12-04",
	}, "\n")
	if err := os.WriteFile(readyPath, []byte(readyCSV), 0o600); err != nil {
		t.Fatalf("write ready csv: %v", err)
	}

	var out, errBuf bytes.Buffer
	if code := run([]string{"--strict", "--require-k5", readyPath}, &out, &errBuf); code != 0 {
		t.Fatalf("expected exit 0 for ready register, got %d (stderr=%q)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "gate_k5=READY (TR-EVX)") {
		t.Fatalf("expected gate_k5=READY (TR-EVX), got %q", out.String())
	}

	warnPath := filepath.Join(dir, "warn.csv")
	warnCSV := strings.ReplaceAll(readyCSV, ",EVX,", ",O1X,")
	if err := os.WriteFile(warnPath, []byte(warnCSV), 0o600); err != nil {
		t.Fatalf("write warn csv: %v", err)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{warnPath, "--strict"}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 with --strict on ambiguity warnings, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "WARN:") {
		t.Fatalf("expected WARN in stderr, got %q", errBuf.String())
	}
}

func TestRunErrorsAndUsage(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run(nil, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on missing path, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--unknown-flag"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on unknown flag, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"no-such-file.csv"}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on missing file, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "error:") {
		t.Fatalf("expected error output, got %q", errBuf.String())
	}

	dir := t.TempDir()
	badPath := filepath.Join(dir, "bad.csv")
	badCSV := strings.Join([]string{
		"check_id,criterion,authority,country_code,candidate_party_id,status,evidence_label,evidence_ref,owner,updated_date",
		"AC-1-EPDK,EPDK,EPDK,TR,EVX,confirmed,U,none,PO,2026-12-04",
	}, "\n")
	if err := os.WriteFile(badPath, []byte(badCSV), 0o600); err != nil {
		t.Fatalf("write bad csv: %v", err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{badPath}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on validation errors, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "ERROR:") {
		t.Fatalf("expected ERROR output, got %q", errBuf.String())
	}
}

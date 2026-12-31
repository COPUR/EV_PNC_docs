package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCLIUsageErrorsRequireK3AndRepoArtifacts(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on missing args, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--bad-flag"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on unknown flag, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{filepath.Join(t.TempDir(), "missing.csv")}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on missing CSV, got %d", code)
	}

	badCSV := filepath.Join(t.TempDir(), "bad.csv")
	badContent := "check_id,question_topic,subject,counterparty,technical_finding,wmi_code,pcp_enrolled,v2g_root_trusted,verification_status,evidence_label,evidence_ref,k3_feeds,pilot_pnc_promise,owner,updated_date\n" +
		"TR11-Q1-AUTOCHARGE,Q1,Trugo,Trugo,evccid_mac_autocharge_not_iso15118_pnc,NL1,not_applicable,not_applicable,pending,U,none,yes,conditional_on_k3,Architect,2026-12-31\n"
	if err := os.WriteFile(badCSV, []byte(badContent), 0o600); err != nil {
		t.Fatalf("write bad csv: %v", err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{badCSV}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on invalid CSV, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "ERROR:") {
		t.Fatalf("expected ERROR diagnostics, got %q", errBuf.String())
	}

	repoCSV := filepath.Join("..", "..", "..", "docs", "compliance", "plt-27-togg-trugo-pnc-evidence.csv")
	repoSpec := filepath.Join("..", "..", "..", "docs", "compliance", "plt-27-togg-trugo-pnc-verification.md")

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--spec", repoSpec, repoCSV}, &out, &errBuf); code != 0 {
		t.Fatalf("expected exit 0 on repo TR-11 register, got %d (stderr=%s)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "toggtrugo-check: OK") {
		t.Fatalf("expected OK summary, got %q", out.String())
	}

	// --require-k3 must fail closed (exit 1) while external Togg/Trugo/Hubject confirmations are pending.
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--require-k3", "--spec", repoSpec, "--", repoCSV}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 with --require-k3 on pending repo baseline, got %d", code)
	}

	greenCSV := filepath.Join(t.TempDir(), "green.csv")
	greenContent := strings.Join([]string{
		"check_id,question_topic,subject,counterparty,technical_finding,wmi_code,pcp_enrolled,v2g_root_trusted,verification_status,evidence_label,evidence_ref,k3_feeds,pilot_pnc_promise,owner,updated_date",
		"TR11-Q1-AUTOCHARGE,Q1,Trugo,Trugo,iso15118_2_pnc_supported,NL1,not_applicable,not_applicable,confirmed,F,PO-REF-Q1,yes,conditional_on_k3,Architect,2026-12-31",
		"TR11-Q2-TOGG-PCP,Q2,Togg,Hubject,iso15118_2_pnc_supported,NL1,yes,not_applicable,confirmed,F,PO-REF-Q2,yes,conditional_on_k3,Architect,2026-12-31",
		"TR11-Q3-TRUGO-V2G-ROOT,Q3,Trugo,Trugo,iso15118_2_pnc_supported,NL1,not_applicable,yes,confirmed,F,PO-REF-Q3,yes,conditional_on_k3,Architect,2026-12-31",
	}, "\n") + "\n"
	if err := os.WriteFile(greenCSV, []byte(greenContent), 0o600); err != nil {
		t.Fatalf("write green csv: %v", err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--require-k3", "--spec", repoSpec, greenCSV}, &out, &errBuf); code != 0 {
		t.Fatalf("expected exit 0 with --require-k3 on confirmed green CSV, got %d (stderr=%s)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "k3_togg_trugo=READY") {
		t.Fatalf("expected READY output, got %q", out.String())
	}
}

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCLIUsageErrorsAndValidRepoShortlist(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on missing args, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--bad-flag"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad flag, got %d", code)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{filepath.Join(t.TempDir(), "nope.csv")}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on missing CSV, got %d", code)
	}

	badCSV := filepath.Join(t.TempDir(), "bad.csv")
	badRow := "psp_id,display_name,law_6493_licensed,preauth_capture,split_payouts,foreign_cards_3ds,tokenization,domestic_fee_bps_range,foreign_fee_bps_range,fixed_fee_kurus,settlement_lag,selection_role,evidence_label,notes\n" +
		"iyzico,iyzico,yes,supported,supported,supported,supported,219-299,290-390,25,T+1,primary,I,only one row\n"
	if err := os.WriteFile(badCSV, []byte(badRow), 0o600); err != nil {
		t.Fatalf("write bad csv: %v", err)
	}
	out.Reset()
	errBuf.Reset()
	if code := run([]string{badCSV}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on invalid shortlist, got %d", code)
	}
	if !strings.Contains(errBuf.String(), "ERROR:") {
		t.Fatalf("expected ERROR output, got %q", errBuf.String())
	}

	repoCSV := filepath.Join("..", "..", "..", "docs", "compliance", "plt-17-psp-comparison.csv")
	repoSpec := filepath.Join("..", "..", "..", "docs", "compliance", "plt-17-psp-preauth-capture-shortlist.md")
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--spec", repoSpec, repoCSV}, &out, &errBuf); code != 0 {
		t.Fatalf("expected exit 0 on repo PSP shortlist, got %d (stderr=%s)", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "pspshortlist-check: OK") {
		t.Fatalf("expected OK output, got %q", out.String())
	}
}

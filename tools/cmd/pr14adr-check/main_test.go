package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPR14ADRCheckCLI(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on missing args, got %d", code)
	}
	if code := run([]string{"--bad-flag"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad flag, got %d", code)
	}

	tmp := t.TempDir()
	missing := filepath.Join(tmp, "missing")
	out.Reset()
	errBuf.Reset()
	if code := run([]string{missing, missing, missing, missing}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on missing files, got %d", code)
	}

	badDoc := filepath.Join(tmp, "bad.md")
	badCSV := filepath.Join(tmp, "bad.csv")
	badIdx := filepath.Join(tmp, "idx.md")
	badA12 := filepath.Join(tmp, "a12.md")
	_ = os.WriteFile(badDoc, []byte("# Empty\n"), 0o600)
	_ = os.WriteFile(badCSV, []byte("item_id,scope,commit_ref,dec_card,dec_status,disposition,rationale,authority_role\n"), 0o600)
	_ = os.WriteFile(badIdx, []byte("# Index\n"), 0o600)
	_ = os.WriteFile(badA12, []byte("# ADR-0012\n"), 0o600)

	out.Reset()
	errBuf.Reset()
	if code := run([]string{badDoc, badCSV, badIdx, badA12}, &out, &errBuf); code != 1 || !strings.Contains(errBuf.String(), "ERROR:") {
		t.Fatalf("expected exit 1 with ERROR diagnostics, got %d (%s)", code, errBuf.String())
	}

	root := filepath.Join("..", "..", "..")
	docPath := filepath.Join(root, "docs", "pilot", "plt-57-pr14-adr-review-resolution.md")
	csvPath := filepath.Join(root, "docs", "pilot", "plt-57-pr14-review-dispositions.csv")
	idxPath := filepath.Join(root, "docs", "adr", "index.md")
	a12Path := filepath.Join(root, "docs", "architecture", "kafka-backend", "adr", "0012-runtime-and-frameworks.md")

	out.Reset()
	errBuf.Reset()
	if code := run([]string{docPath, csvPath, idxPath, a12Path}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "pr14adr-check: OK") {
		t.Fatalf("expected exit 0 with OK summary, got %d (out=%q err=%q)", code, out.String(), errBuf.String())
	}

	origArgs := os.Args
	origExit := exitFunc
	defer func() {
		os.Args = origArgs
		exitFunc = origExit
	}()
	gotCode := -1
	exitFunc = func(code int) { gotCode = code }
	os.Args = []string{"pr14adr-check", docPath, csvPath, idxPath, a12Path}
	main()
	if gotCode != 0 {
		t.Fatalf("main() expected exit 0, got %d", gotCode)
	}
}

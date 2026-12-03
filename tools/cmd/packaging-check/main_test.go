package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixture(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatalf("write fixture %s: %v", name, err)
	}
	return p
}

func TestRunPackagingCheck(t *testing.T) {
	liveCSV := filepath.Join("..", "..", "..", "docs", "architecture", "kafka-backend", "tools", "components_v2_1.csv")

	t.Run("LiveCatalogueStrictFlagAfterAndBeforePath", func(t *testing.T) {
		for _, args := range [][]string{
			{liveCSV, "--strict"},
			{"--strict", liveCSV},
		} {
			var out, errBuf bytes.Buffer
			code := run(args, &out, &errBuf)
			if code != 0 {
				t.Fatalf("run(%v) exit=%d, want 0; stderr=%s", args, code, errBuf.String())
			}
			if !strings.Contains(out.String(), "hub-contracts") || !strings.Contains(out.String(), "ocpi-model") {
				t.Fatalf("unexpected stdout: %s", out.String())
			}
			if errBuf.Len() != 0 {
				t.Fatalf("unexpected stderr: %s", errBuf.String())
			}
		}
	})

	t.Run("MissingPositionalArgReturnsExit2", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		if code := run(nil, &out, &errBuf); code != 2 {
			t.Fatalf("exit=%d, want 2", code)
		}
		if !strings.Contains(errBuf.String(), "usage: packaging-check") {
			t.Fatalf("expected usage message on stderr, got: %s", errBuf.String())
		}
	})

	t.Run("UnknownFlagReturnsExit2", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		if code := run([]string{"--unknown", liveCSV}, &out, &errBuf); code != 2 {
			t.Fatalf("exit=%d, want 2", code)
		}
		if errBuf.Len() == 0 {
			t.Fatalf("expected flag parse error on stderr")
		}
	})

	t.Run("MissingFileReturnsExit1", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		missing := filepath.Join(t.TempDir(), "missing.csv")
		if code := run([]string{missing}, &out, &errBuf); code != 1 {
			t.Fatalf("exit=%d, want 1", code)
		}
		if !strings.Contains(errBuf.String(), "error:") {
			t.Fatalf("expected error diagnostic on stderr, got: %s", errBuf.String())
		}
	})

	t.Run("WarningsFailOnlyUnderStrict", func(t *testing.T) {
		// Concrete stable component (A=0, I=0 => D'=1.00 > 0.50) produces a warning only.
		warnCSV := writeFixture(t, "warn_components.csv",
			"component,repo,kind,abstractness,depends_on\n"+
				"pain-zone,repo-a,lib,0.00,-\n"+
				"caller,repo-b,deployable,0.00,pain-zone\n",
		)

		var outNonStrict, errNonStrict bytes.Buffer
		if code := run([]string{warnCSV}, &outNonStrict, &errNonStrict); code != 0 {
			t.Fatalf("non-strict exit=%d, want 0; stderr=%s", code, errNonStrict.String())
		}
		if !strings.Contains(errNonStrict.String(), "WARN:") {
			t.Fatalf("expected WARN on stderr, got: %s", errNonStrict.String())
		}

		var outStrict, errStrict bytes.Buffer
		if code := run([]string{warnCSV, "--strict"}, &outStrict, &errStrict); code != 1 {
			t.Fatalf("strict exit=%d, want 1", code)
		}
		if !strings.Contains(errStrict.String(), "WARN:") {
			t.Fatalf("expected WARN on stderr in strict mode, got: %s", errStrict.String())
		}
	})

	t.Run("CycleErrorReturnsExit1", func(t *testing.T) {
		cycleCSV := writeFixture(t, "cycle_components.csv",
			"component,repo,kind,abstractness,depends_on\n"+
				"svc-a,repo-a,deployable,0.10,svc-b\n"+
				"svc-b,repo-b,deployable,0.10,svc-a\n",
		)
		var out, errBuf bytes.Buffer
		if code := run([]string{cycleCSV}, &out, &errBuf); code != 1 {
			t.Fatalf("exit=%d, want 1", code)
		}
		if !strings.Contains(errBuf.String(), "ERROR:") {
			t.Fatalf("expected ERROR on stderr, got: %s", errBuf.String())
		}
	})
}

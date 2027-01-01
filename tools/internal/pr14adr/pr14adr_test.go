package pr14adr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPLT57GherkinAndCanonicalPR14Resolution(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	featurePath := filepath.Join(root, "docs", "pilot", "acceptance", "plt", "89_evpnc_docs_pr14_review.feature")
	rawFeature, err := os.ReadFile(featurePath)
	if err != nil {
		t.Fatalf("expected Gherkin feature at %s: %v", featurePath, err)
	}
	featureText := string(rawFeature)
	for _, token := range []string{
		"@PLT-57",
		"@PR-14",
		"@UC-PLT-18",
		"@PLT-FS-08",
		"@PLT-F89",
		"/plt/evpnc-docs-ssot/program-docs-governance/mvp-1/pr14-adr-review-fix/v01/resolve-pr14-review",
	} {
		if !strings.Contains(featureText, token) {
			t.Errorf("Gherkin feature missing traceability token %q", token)
		}
	}

	docPath := filepath.Join(root, "docs", "pilot", "plt-57-pr14-adr-review-resolution.md")
	csvPath := filepath.Join(root, "docs", "pilot", "plt-57-pr14-review-dispositions.csv")
	indexPath := filepath.Join(root, "docs", "adr", "index.md")
	adr12Path := filepath.Join(root, "docs", "architecture", "kafka-backend", "adr", "0012-runtime-and-frameworks.md")

	res, err := ValidateFiles(docPath, csvPath, indexPath, adr12Path)
	if err != nil {
		t.Fatalf("ValidateFiles failed: %v", err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("canonical PLT-57 files have errors: %v", res.Errors)
	}
	if res.ItemCount < 5 || !res.HasADR0012 || !res.HasADR0024 || !res.HasADR0025 || !res.HasCIReviews {
		t.Fatalf("unexpected validation summary: %+v", res)
	}

	// Idempotency: second run returns identical summary.
	res2, err := ValidateFiles(docPath, csvPath, indexPath, adr12Path)
	if err != nil || len(res2.Errors) != 0 || res2.ItemCount != res.ItemCount {
		t.Fatalf("ValidateFiles not idempotent: %+v vs %+v (err=%v)", res, res2, err)
	}
}

func TestPLT57FailClosedCases(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	docBytes, err := os.ReadFile(filepath.Join(root, "docs", "pilot", "plt-57-pr14-adr-review-resolution.md"))
	if err != nil {
		t.Fatal(err)
	}
	csvBytes, err := os.ReadFile(filepath.Join(root, "docs", "pilot", "plt-57-pr14-review-dispositions.csv"))
	if err != nil {
		t.Fatal(err)
	}
	indexBytes, err := os.ReadFile(filepath.Join(root, "docs", "adr", "index.md"))
	if err != nil {
		t.Fatal(err)
	}
	adr12Bytes, err := os.ReadFile(filepath.Join(root, "docs", "architecture", "kafka-backend", "adr", "0012-runtime-and-frameworks.md"))
	if err != nil {
		t.Fatal(err)
	}

	canonicalDoc := string(docBytes)
	canonicalCSV := string(csvBytes)
	canonicalIndex := string(indexBytes)
	canonicalADR12 := string(adr12Bytes)

	t.Run("missing files fail closed", func(t *testing.T) {
		tmp := t.TempDir()
		missing := filepath.Join(tmp, "missing")
		if _, err := ValidateFiles(missing, missing, missing, missing); err == nil {
			t.Fatal("expected missing doc to fail closed")
		}
		d := filepath.Join(tmp, "d.md")
		c := filepath.Join(tmp, "c.csv")
		idx := filepath.Join(tmp, "idx.md")
		_ = os.WriteFile(d, []byte(canonicalDoc), 0o600)
		if _, err := ValidateFiles(d, missing, missing, missing); err == nil {
			t.Fatal("expected missing csv to fail closed")
		}
		_ = os.WriteFile(c, []byte(canonicalCSV), 0o600)
		if _, err := ValidateFiles(d, c, missing, missing); err == nil {
			t.Fatal("expected missing index to fail closed")
		}
		_ = os.WriteFile(idx, []byte(canonicalIndex), 0o600)
		if _, err := ValidateFiles(d, c, idx, missing); err == nil {
			t.Fatal("expected missing adr12 to fail closed")
		}
	})

	t.Run("incomplete markdown or PII leak fails closed", func(t *testing.T) {
		if res := ValidateContent("# Incomplete\n", canonicalCSV, canonicalIndex, canonicalADR12); len(res.Errors) == 0 {
			t.Fatal("expected errors on incomplete markdown")
		}
		if res := ValidateContent(canonicalDoc+"\nContact: leak@gmail.com\n", canonicalCSV, canonicalIndex, canonicalADR12); len(res.Errors) == 0 {
			t.Fatal("expected PII email leak to fail closed")
		}
	})

	t.Run("premature DEC Accepted, missing ADR scope, duplicate ID, or Java 25 regression fails closed", func(t *testing.T) {
		if res := ValidateContent(canonicalDoc, "item_id,scope\nITEM-1,ADR-0012\n", canonicalIndex, canonicalADR12); len(res.Errors) == 0 {
			t.Fatal("expected missing CSV columns to fail closed")
		}
		prematureDEC := canonicalCSV + "REV-99,ADR-0024,077a30b6b773,DEC-38,Accepted,premature,Prematurely marked Accepted,product-owner\n"
		if res := ValidateContent(canonicalDoc, prematureDEC, canonicalIndex, canonicalADR12); len(res.Errors) == 0 {
			t.Fatal("expected premature DEC Accepted status to fail closed")
		}
		dupRow := canonicalCSV + "REV-01,CI-REVIEW,2c41eaeba412,NONE,N/A,closed_superseded,Dup,cicd-agent\n"
		if res := ValidateContent(canonicalDoc, dupRow, canonicalIndex, canonicalADR12); len(res.Errors) == 0 {
			t.Fatal("expected duplicate item_id to fail closed")
		}
		noADR25 := strings.ReplaceAll(canonicalCSV, "ADR-0025", "ADR-0024")
		if res := ValidateContent(canonicalDoc, noADR25, canonicalIndex, canonicalADR12); len(res.Errors) == 0 {
			t.Fatal("expected missing ADR-0025 scope to fail closed")
		}
		regressedADR12 := strings.ReplaceAll(canonicalADR12, "Java 25 (LTS", "Java 26 (non-LTS")
		if res := ValidateContent(canonicalDoc, canonicalCSV, canonicalIndex, regressedADR12); len(res.Errors) == 0 {
			t.Fatal("expected ADR-0012 Java 25 LTS regression to fail closed")
		}
		if res := ValidateContent(canonicalDoc, "\"unclosed quote", canonicalIndex, canonicalADR12); len(res.Errors) == 0 {
			t.Fatal("expected malformed CSV syntax to fail closed")
		}
		if res := ValidateContent(canonicalDoc, canonicalCSV, "# Index without 0025\n", canonicalADR12); len(res.Errors) == 0 {
			t.Fatal("expected missing ADR-0025 note in index.md to fail closed")
		}
		badRows := canonicalCSV +
			",ADR-0012,077a30b6b773,NONE,N/A,disp,rat,product-owner\n" +
			"REV-90,UNKNOWN-SCOPE,077a30b6b773,DEC-99,Proposed,,rat,unknown-role\n"
		if res := ValidateContent(canonicalDoc, badRows, canonicalIndex, canonicalADR12); len(res.Errors) < 3 {
			t.Fatalf("expected errors on empty id, unknown scope, unexpected dec_card, and invalid role: %v", res.Errors)
		}
		missingScopes := "item_id,scope,commit_ref,dec_card,dec_status,disposition,rationale,authority_role\n" +
			"REV-01,PILOT-GATE,only-one-commit,NONE,N/A,superseded,only pilot gate,platform-agent\n"
		if res := ValidateContent(canonicalDoc, missingScopes, canonicalIndex, canonicalADR12); len(res.Errors) < 4 {
			t.Fatalf("expected missing CI commits and ADR-0012/0024/0025 errors, got: %v", res.Errors)
		}
	})
}

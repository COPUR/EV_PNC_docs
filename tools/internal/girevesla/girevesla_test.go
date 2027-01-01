package girevesla

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPLT50GherkinAndCanonicalSLACoverPlan(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	featurePath := filepath.Join(root, "docs", "pilot", "acceptance", "plt", "83_gireve_sla_echx_roles.feature")
	rawFeature, err := os.ReadFile(featurePath)
	if err != nil {
		t.Fatalf("expected Gherkin feature at %s: %v", featurePath, err)
	}
	featureText := string(rawFeature)
	for _, token := range []string{
		"@PLT-50",
		"@TR-28",
		"@UC-PLT-30",
		"@PLT-FS-09",
		"@PLT-F83",
		"/plt/roaming-hub-negotiation/corridor-pilot-readiness/mvp-1/gireve-sla-gap-plan/v01/publish-sla-cover-plan",
	} {
		if !strings.Contains(featureText, token) {
			t.Errorf("Gherkin feature missing traceability token %q", token)
		}
	}

	docPath := filepath.Join(root, "docs", "pilot", "plt-50-gireve-sla-cover-plan-and-echx-roles.md")
	csvPath := filepath.Join(root, "docs", "pilot", "plt-50-gireve-sla-gaps.csv")

	res, err := ValidateFiles(docPath, csvPath)
	if err != nil {
		t.Fatalf("ValidateFiles failed: %v", err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("canonical TR-28 files have errors: %v", res.Errors)
	}
	if res.GapCount < 6 || !res.HasAnnex1 || !res.HasAnnex4 || !res.HasECHXRoles {
		t.Fatalf("unexpected validation summary: %+v", res)
	}

	// Idempotency: second run returns identical summary.
	res2, err := ValidateFiles(docPath, csvPath)
	if err != nil || len(res2.Errors) != 0 || res2.GapCount != res.GapCount {
		t.Fatalf("ValidateFiles not idempotent: %+v vs %+v (err=%v)", res, res2, err)
	}
}

func TestPLT50FailClosedCases(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	docBytes, err := os.ReadFile(filepath.Join(root, "docs", "pilot", "plt-50-gireve-sla-cover-plan-and-echx-roles.md"))
	if err != nil {
		t.Fatal(err)
	}
	csvBytes, err := os.ReadFile(filepath.Join(root, "docs", "pilot", "plt-50-gireve-sla-gaps.csv"))
	if err != nil {
		t.Fatal(err)
	}
	canonicalDoc := string(docBytes)
	canonicalCSV := string(csvBytes)

	t.Run("missing files fail closed", func(t *testing.T) {
		if _, err := ValidateFiles(filepath.Join(t.TempDir(), "missing.md"), filepath.Join(t.TempDir(), "missing.csv")); err == nil {
			t.Fatal("expected missing doc to fail closed")
		}
		tmpDoc := filepath.Join(t.TempDir(), "doc.md")
		_ = os.WriteFile(tmpDoc, []byte(canonicalDoc), 0o600)
		if _, err := ValidateFiles(tmpDoc, filepath.Join(t.TempDir(), "missing.csv")); err == nil {
			t.Fatal("expected missing csv to fail closed")
		}
	})

	t.Run("incomplete markdown fails closed", func(t *testing.T) {
		if res := ValidateContent("# Incomplete\n", canonicalCSV); len(res.Errors) == 0 {
			t.Fatal("expected errors on incomplete markdown")
		}
	})

	t.Run("missing columns, empty cover plan, invalid epistemic status, or missing annex fails closed", func(t *testing.T) {
		if res := ValidateContent(canonicalDoc, "gap_id,source_annex\nGAP-1,Annex 1\n"); len(res.Errors) == 0 {
			t.Fatal("expected missing CSV columns to fail closed")
		}
		noCover := canonicalCSV + "GAP-99,Annex 1,U,24/7 TR,No weekend desk,,Product owner\n"
		if res := ValidateContent(canonicalDoc, noCover); len(res.Errors) == 0 {
			t.Fatal("expected empty cover_plan to fail closed")
		}
		badStatus := canonicalCSV + "GAP-98,Annex 4,GUESSED,24/7 TR,Unverified,Cover plan,Product owner\n"
		if res := ValidateContent(canonicalDoc, badStatus); len(res.Errors) == 0 {
			t.Fatal("expected invalid epistemic_status to fail closed")
		}
		noAnnex4 := strings.ReplaceAll(canonicalCSV, "Annex 4", "Annex 1")
		if res := ValidateContent(canonicalDoc, noAnnex4); len(res.Errors) == 0 {
			t.Fatal("expected CSV missing Annex 4 entries to fail closed")
		}
		dupID := canonicalCSV + "GAP-01,Annex 1,U,24/7 TR,Dup,Cover,Product owner\n"
		if res := ValidateContent(canonicalDoc, dupID); len(res.Errors) == 0 {
			t.Fatal("expected duplicate gap_id to fail closed")
		}
	})
}

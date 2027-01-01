package threatmodel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func livePaths(t *testing.T) (string, string, string) {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	csvPath := filepath.Join(root, "docs", "compliance", "plt-38-stride-threats.csv")
	mdPath := filepath.Join(root, "docs", "compliance", "plt-38-stride-threat-model-edge-ocpi-payments.md")
	featPath := filepath.Join(root, "docs", "pilot", "acceptance", "plt", "47_stride_threat_model_edge_ocpi.feature")
	return csvPath, mdPath, featPath
}

func TestPLT38GherkinAndLiveThreatModelPassAndAreIdempotent(t *testing.T) {
	csvPath, mdPath, featPath := livePaths(t)

	featRaw, err := os.ReadFile(featPath)
	if err != nil {
		t.Fatalf("read feature: %v", err)
	}
	feat := string(featRaw)
	for _, tok := range []string{"@UC-PLT-39", "@PLT-FS-08", "@PLT-F47", "@PLT-38", "@TR-18"} {
		if !strings.Contains(feat, tok) {
			t.Fatalf("feature missing %q", tok)
		}
	}
	if strings.Contains(feat, "is implemented as described") || strings.Contains(feat, "handles that input") {
		t.Fatalf("boilerplate Gherkin forbidden")
	}

	res1, err := ValidateFiles(csvPath, mdPath)
	if err != nil {
		t.Fatalf("ValidateFiles run 1 error: %v", err)
	}
	if len(res1.Errors) > 0 {
		t.Fatalf("unexpected validation errors: %v", res1.Errors)
	}
	res2, err := ValidateFiles(csvPath, mdPath)
	if err != nil {
		t.Fatalf("ValidateFiles run 2 error: %v", err)
	}
	if len(res1.Rows) < 12 || len(res1.Rows) != len(res2.Rows) || res1.HighRiskCount < 6 {
		t.Fatalf("unexpected rows/high risks: res1=%+v res2=%+v", res1, res2)
	}
	if res1.POReviewComplete {
		t.Fatalf("expected POReviewComplete=false while awaiting PO sign-off")
	}
}

func TestValidateFailsClosedOnMissingBoundaryMissingCardFabricatedReviewAndPII(t *testing.T) {
	csvPath, mdPath, _ := livePaths(t)
	rawCSVBytes, err := os.ReadFile(csvPath)
	if err != nil {
		t.Fatalf("read live csv: %v", err)
	}
	rawMDBytes, err := os.ReadFile(mdPath)
	if err != nil {
		t.Fatalf("read live md: %v", err)
	}
	goodCSV := string(rawCSVBytes)
	goodMD := string(rawMDBytes)

	// 1. All rows po_reviewed with valid ref -> POReviewComplete becomes true
	reviewedCSV := strings.ReplaceAll(goodCSV, ",pending_po_review,none,", ",po_reviewed,DEC-PLT38-PO-20270102,")
	resOK := ValidateStrings(reviewedCSV, goodMD)
	if len(resOK.Errors) > 0 || !resOK.POReviewComplete {
		t.Fatalf("expected POReviewComplete=true with 0 errors, got ready=%v errs=%v", resOK.POReviewComplete, resOK.Errors)
	}

	// 2. High risk without backlog card fails closed
	noCardCSV := strings.Replace(goodCSV, ",high,PLT-37,", ",high,none,", 1)
	resNoCard := ValidateStrings(noCardCSV, goodMD)
	if !hasErrContaining(resNoCard.Errors, "backlog card") {
		t.Fatalf("expected missing backlog card error, got %v", resNoCard.Errors)
	}

	// 3. Fabricated po_reviewed with po_review_ref=none fails closed
	fabCSV := strings.Replace(goodCSV, ",pending_po_review,none,", ",po_reviewed,none,", 1)
	resFab := ValidateStrings(fabCSV, goodMD)
	if !hasErrContaining(resFab.Errors, "po_review_ref") {
		t.Fatalf("expected po_review_ref error, got %v", resFab.Errors)
	}

	// 4. Missing mandatory trust boundary TB-05-KEY-VAULT-TR18 fails closed
	noVaultCSV := strings.ReplaceAll(goodCSV, BoundaryKeyVaultTR18, BoundaryDriverEdge)
	resNoVault := ValidateStrings(noVaultCSV, goodMD)
	if !hasErrContaining(resNoVault.Errors, BoundaryKeyVaultTR18) {
		t.Fatalf("expected missing %s error, got %v", BoundaryKeyVaultTR18, resNoVault.Errors)
	}

	// 5. Personal email leak in CSV or Markdown fails closed
	resPII := ValidateStrings(goodCSV, goodMD+"\nContact: architect@gmail.com\n")
	if !hasErrContaining(resPII.Errors, "e-mail") {
		t.Fatalf("expected PII email error, got %v", resPII.Errors)
	}

	// 6. Missing required Markdown section/keyword (e.g. TR-18) fails closed
	resBadMD := ValidateStrings(goodCSV, "# Incomplete spec\n")
	if len(resBadMD.Errors) == 0 {
		t.Fatalf("expected errors for incomplete markdown spec")
	}

	// 7. Bad header columns, duplicate threat_id, invalid severity/stride/date
	resBadHdr := ValidateStrings("wrong,header\n1,2\n", "")
	if !hasErrContaining(resBadHdr.Errors, "header") {
		t.Fatalf("expected header error, got %v", resBadHdr.Errors)
	}
	badValuesCSV := strings.Replace(goodCSV, ",S,critical,", ",INVALID_STRIDE,extreme,", 1)
	badValuesCSV = strings.Replace(badValuesCSV, ",2027-01-01", ",01-01-2027", 1)
	resBadVals := ValidateStrings(badValuesCSV, "")
	if len(resBadVals.Errors) < 3 {
		t.Fatalf("expected multiple field validation errors, got %v", resBadVals.Errors)
	}
}

func hasErrContaining(errs []string, sub string) bool {
	for _, e := range errs {
		if strings.Contains(strings.ToLower(e), strings.ToLower(sub)) {
			return true
		}
	}
	return false
}

package eclearing

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPLT47GherkinAndCanonicalOutreachFiles(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	featurePath := filepath.Join(root, "docs", "pilot", "acceptance", "plt", "80_eclearing_outreach_survey.feature")
	rawFeature, err := os.ReadFile(featurePath)
	if err != nil {
		t.Fatalf("expected Gherkin feature at %s: %v", featurePath, err)
	}
	featureText := string(rawFeature)
	for _, token := range []string{
		"@PLT-47",
		"@TR-15",
		"@UC-PLT-30",
		"@PLT-FS-09",
		"@PLT-F80",
		"/plt/roaming-hub-negotiation/corridor-pilot-readiness/mvp-1/eclearing-outreach-survey/v01/track-eclearing-outreach",
	} {
		if !strings.Contains(featureText, token) {
			t.Errorf("Gherkin feature missing traceability token %q", token)
		}
	}

	docPath := filepath.Join(root, "docs", "pilot", "plt-47-eclearing-outreach-and-survey.md")
	csvPath := filepath.Join(root, "docs", "pilot", "plt-47-eclearing-questions.csv")

	res, err := ValidateFiles(docPath, csvPath)
	if err != nil {
		t.Fatalf("ValidateFiles returned error: %v", err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("canonical TR-15 artifacts have validation errors: %v", res.Errors)
	}
	if res.Wave1BusinessCount != 5 || res.Wave2TechnicalCount != 17 {
		t.Fatalf("expected 5 Wave 1 + 17 Wave 2 questions, got %d + %d", res.Wave1BusinessCount, res.Wave2TechnicalCount)
	}

	// Idempotency check.
	res2, err := ValidateFiles(docPath, csvPath)
	if err != nil || len(res2.Errors) != 0 || res2.Wave1BusinessCount != res.Wave1BusinessCount || res2.Wave2TechnicalCount != res.Wave2TechnicalCount {
		t.Fatalf("ValidateFiles not idempotent: %+v vs %+v (err=%v)", res, res2, err)
	}

	// Technical survey gate state machine.
	if err := CanDispatchTechnicalSurvey(false, false); err == nil {
		t.Fatal("expected technical survey blocked when business email not sent")
	}
	if err := CanDispatchTechnicalSurvey(true, false); err == nil {
		t.Fatal("expected technical survey blocked before business reply received")
	}
	if err := CanDispatchTechnicalSurvey(true, true); err != nil {
		t.Fatalf("expected technical survey unlocked after business email sent and reply received, got: %v", err)
	}
}

func TestPLT47FailClosedCases(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	docBytes, err := os.ReadFile(filepath.Join(root, "docs", "pilot", "plt-47-eclearing-outreach-and-survey.md"))
	if err != nil {
		t.Fatal(err)
	}
	csvBytes, err := os.ReadFile(filepath.Join(root, "docs", "pilot", "plt-47-eclearing-questions.csv"))
	if err != nil {
		t.Fatal(err)
	}
	canonicalDoc := string(docBytes)
	canonicalCSV := string(csvBytes)

	t.Run("missing files fail closed", func(t *testing.T) {
		if _, err := ValidateFiles(filepath.Join(t.TempDir(), "missing.md"), filepath.Join(t.TempDir(), "missing.csv")); err == nil {
			t.Fatal("expected missing files to return error")
		}
		tmpDoc := filepath.Join(t.TempDir(), "doc.md")
		_ = os.WriteFile(tmpDoc, []byte(canonicalDoc), 0o600)
		if _, err := ValidateFiles(tmpDoc, filepath.Join(t.TempDir(), "missing.csv")); err == nil {
			t.Fatal("expected missing csv to return error")
		}
	})

	t.Run("incomplete markdown fails closed", func(t *testing.T) {
		res := ValidateContent("# Empty\n", canonicalCSV)
		if len(res.Errors) == 0 {
			t.Fatal("expected errors for incomplete markdown")
		}
	})

	t.Run("malformed CSV or missing Q-EC question fails closed", func(t *testing.T) {
		if res := ValidateContent(canonicalDoc, "question_id,wave\nQ-EC-01,wave2_technical\n"); len(res.Errors) == 0 {
			t.Fatal("expected error for missing CSV columns")
		}
		trimmedCSV := strings.Replace(canonicalCSV, "Q-EC-22,", "Q-EC-99,", 1)
		if res := ValidateContent(canonicalDoc, trimmedCSV); len(res.Errors) == 0 {
			t.Fatal("expected error when Q-EC-22 is missing or Q-EC-99 is unknown")
		}
		wrongWaveCSV := strings.Replace(canonicalCSV, "Q-EC-10,wave1_business,phase_5,business_email_first", "Q-EC-10,wave2_technical,phase_5,after_business_reply", 1)
		if res := ValidateContent(canonicalDoc, wrongWaveCSV); len(res.Errors) == 0 {
			t.Fatal("expected error when Q-EC-10 is assigned to wave2_technical")
		}
		ungatedTechCSV := strings.Replace(canonicalCSV, "Q-EC-01,wave2_technical,phase_5,after_business_reply", "Q-EC-01,wave2_technical,phase_5,immediate", 1)
		if res := ValidateContent(canonicalDoc, ungatedTechCSV); len(res.Errors) == 0 {
			t.Fatal("expected error when technical survey question is not gated on after_business_reply")
		}
		dupCSV := canonicalCSV + "Q-EC-01,wave2_technical,phase_5,after_business_reply,queued,duplicate\n"
		if res := ValidateContent(canonicalDoc, dupCSV); len(res.Errors) == 0 {
			t.Fatal("expected error on duplicate question_id")
		}
	})
}

package pspshortlist

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validCSV() string {
	return strings.Join([]string{
		"psp_id,display_name,law_6493_licensed,preauth_capture,split_payouts,foreign_cards_3ds,tokenization,domestic_fee_bps_range,foreign_fee_bps_range,fixed_fee_kurus,settlement_lag,selection_role,evidence_label,notes",
		"iyzico,iyzico,yes,supported,supported,supported,supported,219-299,290-390,25,T+1_to_T+7,primary,I,Marketplace split payout + pre-auth/partial capture + MIT tokenization",
		"paytr,PayTR,yes,supported,supported,supported,supported,199-289,280-380,0,T+1_to_T+7,fallback,I,Marketplace split payout + Direct API pre-auth/capture + card storage",
		"parampos,ParamPOS,yes,supported,supported,supported,supported,210-310,295-395,25,T+1_to_T+7,benchmark,I,Licensed payment/e-money institution benchmark",
		"masterpass,Masterpass Turkiye,via_acquirer,via_acquirer,unsupported,supported,supported,acquirer_passthrough,acquirer_passthrough,0,via_acquirer,wallet_vault_only,F,Tokenization vault only; requires paired Law 6493 PSP or bank VPOS",
	}, "\n") + "\n"
}

func validSpecMarkdown() string {
	return `# PLT-17 (P0-11): PSP Shortlist for Pre-Authorization and Capture

- Card: PLT-17 (P0-11)
- UseCaseId: UC-PLT-24
- FeatureSetId: PLT-FS-08
- FeatureId: PLT-F27
- Depends on: P0-05 (non-custodial money flow under Law No. 6493)

## Candidate Comparison
Evaluates Masterpass, iyzico, PayTR, and ParamPOS across pre-auth/capture, split payouts, foreign cards with 3DS, tokenization, and fees per transaction.

## Primary and Fallback Selection
- Primary PSP: iyzico
- Fallback PSP: PayTR
`
}

func TestValidateValidShortlistAndDeterminism(t *testing.T) {
	r1, err := Validate(strings.NewReader(validCSV()), strings.NewReader(validSpecMarkdown()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(r1.Errors) != 0 {
		t.Fatalf("expected 0 errors, got %v", r1.Errors)
	}
	if r1.PrimaryPSP != "iyzico" || r1.FallbackPSP != "paytr" {
		t.Fatalf("unexpected primary/fallback: primary=%q fallback=%q", r1.PrimaryPSP, r1.FallbackPSP)
	}
	if len(r1.Rows) != 4 {
		t.Fatalf("expected 4 rows, got %d", len(r1.Rows))
	}

	r2, err := Validate(strings.NewReader(validCSV()), strings.NewReader(validSpecMarkdown()))
	if err != nil {
		t.Fatalf("unexpected error on second run: %v", err)
	}
	if r1.PrimaryPSP != r2.PrimaryPSP || r1.FallbackPSP != r2.FallbackPSP || len(r2.Errors) != 0 {
		t.Fatalf("validation is not deterministic")
	}
}

func TestValidateRejectsInvalidCSVAndSpecViolations(t *testing.T) {
	if _, err := Validate(strings.NewReader(""), nil); err == nil {
		t.Fatalf("expected error on empty CSV")
	}
	if _, err := Validate(strings.NewReader("bad,header\n1,2\n"), nil); err == nil {
		t.Fatalf("expected error on invalid CSV header")
	}

	cases := []struct {
		name    string
		csvMod  func(string) string
		specMod func(string) string
		wantErr string
	}{
		{
			name: "fewer than 4 PSPs",
			csvMod: func(s string) string {
				lines := strings.Split(strings.TrimSpace(s), "\n")
				return strings.Join(lines[:4], "\n") + "\n"
			},
			wantErr: "at least 4",
		},
		{
			name: "missing masterpass mandatory candidate",
			csvMod: func(s string) string {
				return strings.ReplaceAll(s, "masterpass,", "sipay,")
			},
			wantErr: "masterpass",
		},
		{
			name: "primary lacking split payouts",
			csvMod: func(s string) string {
				return strings.Replace(s, "iyzico,iyzico,yes,supported,supported", "iyzico,iyzico,yes,supported,unsupported", 1)
			},
			wantErr: "split_payouts",
		},
		{
			name: "two primary PSPs selected",
			csvMod: func(s string) string {
				return strings.Replace(s, ",fallback,", ",primary,", 1)
			},
			wantErr: "exactly one primary",
		},
		{
			name: "invalid domestic fee format",
			csvMod: func(s string) string {
				return strings.Replace(s, "219-299", "free", 1)
			},
			wantErr: "domestic_fee_bps_range",
		},
		{
			name: "fabricated F label on indicative unverified fee row",
			csvMod: func(s string) string {
				return strings.Replace(s, ",primary,I,", ",primary,X,", 1)
			},
			wantErr: "evidence_label",
		},
		{
			name: "spec missing primary PSP name",
			specMod: func(s string) string {
				return strings.ReplaceAll(s, "iyzico", "otherpsp")
			},
			wantErr: "spec markdown",
		},
		{
			name: "leaked email in notes or spec",
			specMod: func(s string) string {
				return s + "\nContact sales@example.com\n"
			},
			wantErr: "e-mail",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			csvText := validCSV()
			if tc.csvMod != nil {
				csvText = tc.csvMod(csvText)
			}
			specText := validSpecMarkdown()
			if tc.specMod != nil {
				specText = tc.specMod(specText)
			}
			res, err := Validate(strings.NewReader(csvText), strings.NewReader(specText))
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}
			if len(res.Errors) == 0 {
				t.Fatalf("expected error containing %q, got none", tc.wantErr)
			}
			joined := strings.ToLower(strings.Join(res.Errors, "; "))
			if !strings.Contains(joined, strings.ToLower(tc.wantErr)) {
				t.Fatalf("expected error containing %q, got %q", tc.wantErr, joined)
			}
		})
	}
}

func TestValidateFilesAgainstRepositoryArtifacts(t *testing.T) {
	if _, err := ValidateFiles(filepath.Join(t.TempDir(), "missing.csv"), ""); err == nil {
		t.Fatalf("expected error on missing CSV file")
	}

	tmpCSV := filepath.Join(t.TempDir(), "ok.csv")
	if err := os.WriteFile(tmpCSV, []byte(validCSV()), 0o600); err != nil {
		t.Fatalf("write tmp csv: %v", err)
	}
	if _, err := ValidateFiles(tmpCSV, filepath.Join(t.TempDir(), "missing-spec.md")); err == nil {
		t.Fatalf("expected error on missing spec file")
	}

	repoCSV := filepath.Join("..", "..", "..", "docs", "compliance", "plt-17-psp-comparison.csv")
	repoSpec := filepath.Join("..", "..", "..", "docs", "compliance", "plt-17-psp-preauth-capture-shortlist.md")
	res, err := ValidateFiles(repoCSV, repoSpec)
	if err != nil {
		t.Fatalf("ValidateFiles failed: %v", err)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("repo PSP shortlist errors: %v", res.Errors)
	}
}

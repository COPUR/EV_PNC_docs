package toggtrugo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pendingBaselineCSV() string {
	return strings.Join([]string{
		"check_id,question_topic,subject,counterparty,technical_finding,wmi_code,pcp_enrolled,v2g_root_trusted,verification_status,evidence_label,evidence_ref,k3_feeds,pilot_pnc_promise,owner,updated_date",
		"TR11-Q1-AUTOCHARGE,Is Togg/Trugo AutoCharge (Tak ve Calistir) ISO 15118-2 Plug&Charge?,Trugo AutoCharge / Togg T10X & T10F,Trugo / Togg,evccid_mac_autocharge_not_iso15118_pnc,NL1,not_applicable,not_applicable,assessed_public_baseline,I,PUBLIC-TRUGO-TAK-CALISTIR-ADR0019,yes,prohibited,Architect / PnC,2026-12-31",
		"TR11-Q2-TOGG-PCP,Are Togg WMI (NL1) and OEM provisioning certificates (PCIDs) in the Hubject PCP?,Togg OEM Provisioning Certificates & WMI,Hubject OPCP / Togg,pending_hubject_pcp_and_oem_confirmation,NL1,unknown,not_applicable,pending,U,none,yes,prohibited,Architect / PO / BD,2026-12-31",
		"TR11-Q3-TRUGO-V2G-ROOT,Do Trugo DC EVSEs trust Hubject V2G Root CAs and validate ISO 15118-2 contract certificates?,Trugo Corridor DC EVSEs,Trugo / Hubject,pending_trugo_evse_pki_confirmation,NL1,not_applicable,unknown,pending,U,none,yes,prohibited,Architect / PO / BD,2026-12-31",
	}, "\n") + "\n"
}

func confirmedAllGreenCSV() string {
	return strings.Join([]string{
		"check_id,question_topic,subject,counterparty,technical_finding,wmi_code,pcp_enrolled,v2g_root_trusted,verification_status,evidence_label,evidence_ref,k3_feeds,pilot_pnc_promise,owner,updated_date",
		"TR11-Q1-AUTOCHARGE,Is AutoCharge ISO 15118-2 Plug&Charge and does Togg/Trugo also support ISO 15118-2 CertificateInstallation/PaymentDetails?,Trugo / Togg,Trugo / Togg,iso15118_2_pnc_supported,NL1,not_applicable,not_applicable,confirmed,F,PO-ARCHIVE-2026-12-31-TRUGO-ISO15118-TEST,yes,conditional_on_k3,Architect / PnC,2026-12-31",
		"TR11-Q2-TOGG-PCP,Are Togg WMI (NL1) and PCIDs in Hubject PCP?,Togg T10X/T10F,Hubject / Togg,iso15118_2_pnc_supported,NL1,yes,not_applicable,confirmed,F,PO-ARCHIVE-2026-12-31-HUBJECT-PCP-NL1,yes,conditional_on_k3,Architect / PO / BD,2026-12-31",
		"TR11-Q3-TRUGO-V2G-ROOT,Do Trugo EVSEs trust Hubject V2G Root CA?,Trugo EVSEs,Trugo / Hubject,iso15118_2_pnc_supported,NL1,not_applicable,yes,confirmed,F,PO-ARCHIVE-2026-12-31-TRUGO-V2GROOT-BENCH,yes,conditional_on_k3,Architect / PO / BD,2026-12-31",
	}, "\n") + "\n"
}

func confirmedNegativeWrittenAnswersCSV() string {
	return strings.Join([]string{
		"check_id,question_topic,subject,counterparty,technical_finding,wmi_code,pcp_enrolled,v2g_root_trusted,verification_status,evidence_label,evidence_ref,k3_feeds,pilot_pnc_promise,owner,updated_date",
		"TR11-Q1-AUTOCHARGE,Is AutoCharge ISO 15118-2 Plug&Charge?,Trugo / Togg,Trugo,evccid_mac_autocharge_not_iso15118_pnc,NL1,not_applicable,not_applicable,confirmed,F,PO-ARCHIVE-2026-12-31-TRUGO-REPLY-Q1,yes,prohibited,Architect / PnC,2026-12-31",
		"TR11-Q2-TOGG-PCP,Are Togg WMI and PCIDs in Hubject PCP?,Togg,Hubject,not_enrolled_in_hubject_pcp,NL1,no,not_applicable,confirmed,F,PO-ARCHIVE-2026-12-31-HUBJECT-REPLY-Q2,yes,prohibited,Architect / PO / BD,2026-12-31",
		"TR11-Q3-TRUGO-V2G-ROOT,Do Trugo EVSEs trust Hubject V2G Root?,Trugo,Trugo,v2g_root_not_trusted,NL1,not_applicable,no,confirmed,F,PO-ARCHIVE-2026-12-31-TRUGO-REPLY-Q3,yes,prohibited,Architect / PO / BD,2026-12-31",
	}, "\n") + "\n"
}

func validSpecMarkdown() string {
	return `# PLT-27 (TR-11): Togg and Trugo ISO 15118 Plug&Charge & Hubject V2G PKI Verification

- Card: PLT-27 (TR-11)
- UseCaseId: UC-PLT-21
- FeatureSetId: PLT-FS-08
- FeatureId: PLT-F36
- Gate: K3 (go-no-go.md)

## Written Technical Answers & Baseline Assessment
1. TR11-Q1-AUTOCHARGE: Trugo "Tak ve Çalıştır" (AutoCharge) uses DIN 70121 / EVCCID MAC-address binding inside the closed Togg/Trumore/Trugo ecosystem and is NOT ISO 15118-2 X.509 contract-certificate Plug&Charge.
2. TR11-Q2-TOGG-PCP: Togg's World Manufacturer Identifier (WMI) is NL1 (Türkiye ISO 3779 NL-NR range). Enrollment of Togg OEM Provisioning Certificates (PCIDs) in the Hubject Provisioning Certificate Pool (PCP) requires written Hubject OPCP / Togg confirmation.
3. TR11-Q3-TRUGO-V2G-ROOT: Whether Trugo DC EVSEs trust the Hubject V2G Root CA and perform ISO 15118-2 TLS + contract-certificate chain validation requires written Trugo engineering confirmation or an on-charger PCAP/TLS bench test.

## Gate K3 Feed & Pilot Promise Rule
Result feeds K3 (>= 20 ISO 15118-2 EVSEs + written Togg/Trugo confirmation). No Plug&Charge promise is permitted in the pilot without confirmed K3 clearance; bilateral OCPI 2.2.1 (PLT-26) and AD_HOC_USER guest charging (NAV-2 / ADR-0006) serve Togg drivers and Trugo stops in the interim.
`
}

func TestValidateBaselineAndK3Transitions(t *testing.T) {
	r1, err := Validate(strings.NewReader(pendingBaselineCSV()), strings.NewReader(validSpecMarkdown()))
	if err != nil {
		t.Fatalf("unexpected error on baseline: %v", err)
	}
	if len(r1.Errors) != 0 {
		t.Fatalf("expected 0 errors on baseline, got %v", r1.Errors)
	}
	if len(r1.Rows) != 3 {
		t.Fatalf("expected 3 canonical TR-11 rows, got %d", len(r1.Rows))
	}
	if r1.K3ToggTrugoPnCReady {
		t.Fatalf("baseline must keep K3ToggTrugoPnCReady=false while external confirmations are pending")
	}
	if r1.PilotPnCPromiseAllowed {
		t.Fatalf("baseline must keep PilotPnCPromiseAllowed=false")
	}

	// Determinism check (idempotency scenario).
	r2, err := Validate(strings.NewReader(pendingBaselineCSV()), strings.NewReader(validSpecMarkdown()))
	if err != nil {
		t.Fatalf("unexpected error on second run: %v", err)
	}
	if r1.K3ToggTrugoPnCReady != r2.K3ToggTrugoPnCReady || r1.PilotPnCPromiseAllowed != r2.PilotPnCPromiseAllowed || len(r2.Errors) != 0 {
		t.Fatalf("validation is not deterministic")
	}

	// Confirmed all-green path unlocks K3 Togg/Trugo PnC readiness.
	green, err := Validate(strings.NewReader(confirmedAllGreenCSV()), strings.NewReader(validSpecMarkdown()))
	if err != nil {
		t.Fatalf("unexpected error on confirmed green CSV: %v", err)
	}
	if len(green.Errors) != 0 {
		t.Fatalf("expected 0 errors on confirmed green CSV, got %v", green.Errors)
	}
	if !green.K3ToggTrugoPnCReady || !green.PilotPnCPromiseAllowed {
		t.Fatalf("expected K3ToggTrugoPnCReady=true and PilotPnCPromiseAllowed=true when all 3 checks are confirmed F-labelled positive, got %+v", green)
	}

	// Confirmed negative written answers close the questions cleanly with K3 PnC ready = false and promise prohibited.
	negConfirmed, err := Validate(strings.NewReader(confirmedNegativeWrittenAnswersCSV()), strings.NewReader(validSpecMarkdown()))
	if err != nil {
		t.Fatalf("unexpected error on confirmed negative CSV: %v", err)
	}
	if len(negConfirmed.Errors) != 0 {
		t.Fatalf("expected 0 errors on confirmed negative CSV, got %v", negConfirmed.Errors)
	}
	if negConfirmed.K3ToggTrugoPnCReady || negConfirmed.PilotPnCPromiseAllowed {
		t.Fatalf("expected K3ToggTrugoPnCReady=false and PilotPnCPromiseAllowed=false when written answers confirm non-enrollment")
	}
}

func TestValidateRejectsPolicyAndSchemaViolations(t *testing.T) {
	if _, err := Validate(strings.NewReader(""), nil); err == nil {
		t.Fatalf("expected error on empty CSV")
	}
	if _, err := Validate(strings.NewReader("bad,header\n1,2\n"), nil); err == nil {
		t.Fatalf("expected error on missing required columns")
	}

	cases := []struct {
		name    string
		csvMod  func(string) string
		specMod func(string) string
		wantErr string
	}{
		{
			name: "missing mandatory question check_id",
			csvMod: func(s string) string {
				lines := strings.Split(strings.TrimSpace(s), "\n")
				return strings.Join(lines[:3], "\n") + "\n"
			},
			wantErr: "missing required check_id",
		},
		{
			name: "unknown check_id",
			csvMod: func(s string) string {
				return strings.Replace(s, "TR11-Q3-TRUGO-V2G-ROOT", "TR11-Q9-BOGUS", 1)
			},
			wantErr: "unknown check_id",
		},
		{
			name: "duplicate check_id",
			csvMod: func(s string) string {
				lines := strings.Split(strings.TrimSpace(s), "\n")
				lines = append(lines, lines[1])
				return strings.Join(lines, "\n") + "\n"
			},
			wantErr: "duplicate check_id",
		},
		{
			name: "invalid WMI code format",
			csvMod: func(s string) string {
				return strings.Replace(s, ",NL1,", ",nl,", 1)
			},
			wantErr: "wmi_code",
		},
		{
			name: "unverified pilot PnC promise while pending",
			csvMod: func(s string) string {
				return strings.Replace(s, ",yes,prohibited,", ",yes,conditional_on_k3,", 1)
			},
			wantErr: "pilot_pnc_promise",
		},
		{
			name: "fabricated F label with none evidence_ref",
			csvMod: func(s string) string {
				return strings.Replace(s, ",pending,U,none,", ",pending,F,none,", 1)
			},
			wantErr: "evidence_ref",
		},
		{
			name: "confirmed status without F label",
			csvMod: func(s string) string {
				return strings.Replace(s, ",pending,U,none,", ",confirmed,I,REF-123,", 1)
			},
			wantErr: `evidence_label "F"`,
		},
		{
			name: "k3_feeds set to no",
			csvMod: func(s string) string {
				return strings.Replace(s, ",yes,prohibited,", ",no,prohibited,", 1)
			},
			wantErr: "k3_feeds",
		},
		{
			name: "Q2 missing pcp_enrolled boolean/unknown",
			csvMod: func(s string) string {
				return strings.Replace(s, "NL1,unknown,not_applicable,pending", "NL1,not_applicable,not_applicable,pending", 1)
			},
			wantErr: "pcp_enrolled",
		},
		{
			name: "Q3 missing v2g_root_trusted boolean/unknown",
			csvMod: func(s string) string {
				return strings.Replace(s, "NL1,not_applicable,unknown,pending", "NL1,not_applicable,not_applicable,pending", 1)
			},
			wantErr: "v2g_root_trusted",
		},
		{
			name: "invalid ISO date",
			csvMod: func(s string) string {
				return strings.Replace(s, "2026-12-31", "31-12-2026", 1)
			},
			wantErr: "updated_date",
		},
		{
			name: "spec missing no-promise K3 guardrail",
			specMod: func(s string) string {
				return "# Incomplete Spec\nMentions Togg and Trugo only.\n"
			},
			wantErr: "spec markdown missing required",
		},
		{
			name: "personal email leaked in spec",
			specMod: func(s string) string {
				return s + "\nContact engineer@trugo.com.tr for logs.\n"
			},
			wantErr: "e-mail",
		},
		{
			name: "personal email leaked in CSV evidence_ref",
			csvMod: func(s string) string {
				return strings.Replace(s, "PUBLIC-TRUGO-TAK-CALISTIR-ADR0019", "alice@togg.com.tr", 1)
			},
			wantErr: "e-mail",
		},
		{
			name: "empty check_id and empty subject fields",
			csvMod: func(s string) string {
				return strings.Replace(s, "TR11-Q3-TRUGO-V2G-ROOT,Do Trugo DC EVSEs trust Hubject V2G Root CAs and validate ISO 15118-2 contract certificates?,Trugo Corridor DC EVSEs", ",,", 1)
			},
			wantErr: "non-empty",
		},
		{
			name: "invalid technical_finding tri-state status label and promise mode",
			csvMod: func(s string) string {
				return strings.Replace(s, "evccid_mac_autocharge_not_iso15118_pnc,NL1,not_applicable,not_applicable,assessed_public_baseline,I,PUBLIC-TRUGO-TAK-CALISTIR-ADR0019,yes,prohibited", "bad_finding,NL1,bad_pcp,bad_v2g,bad_status,Z,REF-1,yes,bad_promise", 1)
			},
			wantErr: "invalid technical_finding",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			csvText := pendingBaselineCSV()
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
				t.Fatalf("expected validation error containing %q, got none", tc.wantErr)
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
	if err := os.WriteFile(tmpCSV, []byte(pendingBaselineCSV()), 0o600); err != nil {
		t.Fatalf("write tmp csv: %v", err)
	}
	if _, err := ValidateFiles(tmpCSV, filepath.Join(t.TempDir(), "missing-spec.md")); err == nil {
		t.Fatalf("expected error on missing spec file")
	}

	repoCSV := filepath.Join("..", "..", "..", "docs", "compliance", "plt-27-togg-trugo-pnc-evidence.csv")
	repoSpec := filepath.Join("..", "..", "..", "docs", "compliance", "plt-27-togg-trugo-pnc-verification.md")
	res, err := ValidateFiles(repoCSV, repoSpec)
	if err != nil {
		t.Fatalf("ValidateFiles failed on repo artifacts: %v", err)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("repo TR-11 verification errors: %v", res.Errors)
	}
	if res.K3ToggTrugoPnCReady || res.PilotPnCPromiseAllowed {
		t.Fatalf("repo TR-11 baseline must not report K3 PnC ready or allow pilot PnC promise without external F evidence")
	}
}

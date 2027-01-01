package hubneg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validHubNegotiationMarkdown() string {
	return strings.Join([]string{
		"# PLT-28 (B-01): Hubject and GIREVE Commercial Negotiation One-Sheet",
		"",
		"> **Public repository note.** Per go-no-go.md, this public repository never publishes the actual K6 EUR ceiling (K6_CAP stays in the Product Owner's private working file). Worked examples below use an illustrative 1.0000x K6_CAP index (1,000.00 index units, non-binding dummy scale) to verify the 65% / 85% / 95% / 100% Ackerman tapering steps and precise non-round final offer arithmetic.",
		"",
		"- Card: PLT-28 (B-01)",
		"- UseCaseId: UC-PLT-30",
		"- FeatureSetId: PLT-FS-09",
		"- FeatureId: PLT-F37",
		"",
		"## Human-Led Meeting Governance",
		"",
		"Human runs the meetings: the BizDev lead and Product Owner conduct all live Hubject and GIREVE calls, fee counter-offers, DPA/KVKK redlines, and contract approvals. AI agents prepare this playbook and run hubneg-check verification only.",
		"",
		"## 1. Commercial Targets and Ackerman Ladder Toward K6",
		"",
		"- **Hubject target:** OICP 2.3 online EMP onboarding + ZES corridor roaming (K1-H) + OPCP evaluation within the hub's allocated share of K6_CAP, zero multi-year lock-in.",
		"- **GIREVE target:** Standalone PNCP managed Plug&Charge (\"create, build, sign and store\") without mandatory BOOST! roaming bundle (ADR-0005), priced within the hub's allocated share of K6_CAP.",
		"- **Ackerman ladder (65% / 85% / 95% / 100% toward K6 ceiling):**",
		"  1. **Step 1 — 65% anchor (0.6500 x K6_hub):** Opening buyer offer at 65% of the private per-hub K6 allocation (illustrative index: 650.00 units).",
		"  2. **Step 2 — 85% counter (0.8500 x K6_hub):** First concession (+20 percentage points) paired with pilot reference and Plug&Charge session volume commitments (illustrative index: 850.00 units).",
		"  3. **Step 3 — 95% counter (0.9500 x K6_hub):** Second tapering concession (+10 percentage points) contingent on <= 12 months initial term and KVKK Art. 9 addendum (illustrative index: 950.00 units).",
		"  4. **Step 4 — 100% hard ceiling (1.0000 x K6_hub, precise final number):** Final tapering concession (+5 percentage points) expressed as an exact non-round figure derived from the private K6_hub cap minus a fractional precision offset — illustrative final number: **997.35 index units** (never a round 1000 or 00 ending) to signal zero remaining budget authority at the K6 walk-away gate.",
		"",
		"## 2. Non-Cash Terms to Trade",
		"",
		"### Pilot Reference",
		"- Co-authored Istanbul–Bodrum corridor Plug&Charge and smart-routing pilot reference / case study (subject to mutual written approval after Gate K1–K8 review).",
		"",
		"### Plug&Charge Volume",
		"- Committed ISO 15118-2 Plug&Charge (ADR-0003) corridor test and ramp-up session volume routed through the winning Contract Certificate Pool (K2).",
		"",
		"### KVKK Clause",
		"- Pre-drafted Turkish Law No. 6698 (KVKK Art. 9 / TR-05) cross-border transfer and controller/processor schedule aligned with GIREVE GTC Art. 14 and Hubject DPA to reduce hub legal review friction (K4).",
		"",
		"### Term <= 12 Months",
		"- Initial contract term <= 12 months (12 months maximum, zero automatic multi-year lock-in, explicit exit/review gate tied to corridor pilot results per K6).",
		"",
		"## 3. Accusation Audit",
		"",
		"- Core hub objection addressed: \"a Turkish start-up with almost no CPOs on your hub\"",
		"- Opener: *\"You are probably looking at us and thinking we are a Turkish start-up with almost no CPOs on your hub today, asking for flexible first-year terms and legal addenda before bringing European-scale roaming volume.\"*",
		"",
		"## 4. Calibrated Questions",
		"",
		"1. How have early-market eMSPs structured their first 12 months on your hub when domestic CPO density is still concentrated in one or two operators?",
		"2. What flexibility exists to unbundle standalone Plug&Charge certificate pool access from a full roaming tier while our corridor volume ramps?",
		"3. How can our pre-drafted KVKK Art. 9 transfer schedule make your legal team's sign-off faster rather than slower?",
		"4. What onboarding milestones matter most to your commercial team if we trade a public Istanbul–Bodrum corridor Plug&Charge reference for a 12-month pilot ceiling?",
		"",
		"## 5. Black Swans (Three Per Hub)",
		"",
		"### Hubject Black Swans",
		"1. **HBJ-BS-1 (ZES commercial/technical activation gap on OICP):** Even after signing Hubject OICP 2.3, ZES bilateral EMP whitelisting or tariff activation in HBS could stall K1-H beyond the 3-month median onboarding window.",
		"2. **HBJ-BS-2 (Hubject-GIREVE-Irdeto PnC interop bridge commercial reality):** The June 2025 cross-pool Plug&Charge announcement (ADR-0003) may already allow certificates issued in one pool to resolve in the other, changing whether Hubject wants a lighthouse Türkiye interop reference over upfront fixed fees.",
		"3. **HBJ-BS-3 (Fiscal year-end regional expansion KPI vs. support-load fear):** Hubject BD may care less about Year-1 fixed fee maximization than avoiding high-touch onboarding support tickets from an uncertified online EMP (10s authorize SLA, ADR-0002).",
		"",
		"### GIREVE Black Swans",
		"1. **GIR-BS-1 (Standalone PNCP unbundling from BOOST!):** Internal GIREVE product packaging may permit selling PNCP (\"create, build, sign and store\") standalone without a BOOST! roaming licence (ADR-0005 open question 1) when positioned as a dedicated ISO 15118-2 certificate-issuance pilot.",
		"2. **GIR-BS-2 (Zero Turkish CPO footprint creates lighthouse appetite):** Because GIREVE currently has zero Turkish CPOs on its roaming marketplace (ADR-0005), establishing the first Türkiye PNCP eMSP reference and GTC Art. 14 / KVKK template may carry strategic market-entry value exceeding Year-1 licence fees.",
		"3. **GIR-BS-3 (Post-2026-09-22 mTLS & CCP operational readiness):** Following GIREVE's mandatory mTLS cutover (2026-09-22, ADR-0003), GIREVE's onboarding bottleneck may be customer PKI/mTLS readiness rather than commercial discounting—meaning a pre-tested mock/mTLS client lowers their delivery cost.",
		"",
	}, "\n")
}

func TestValidateValidHubPlaybookPassesAndIsDeterministic(t *testing.T) {
	first, err := Validate(strings.NewReader(validHubNegotiationMarkdown()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(first.Errors) != 0 {
		t.Fatalf("expected 0 errors, got %v", first.Errors)
	}
	if !first.HasAckermanLadder || !first.HasPreciseFinalNumber || !first.HasK6RedactionGuard {
		t.Fatalf("expected Ackerman & K6 flags true: %+v", first)
	}
	if !first.HasPilotReference || !first.HasPnCVolume || !first.HasKVKKClause || !first.HasTermMax12Months {
		t.Fatalf("expected all 4 non-cash trade flags true: %+v", first)
	}
	if !first.HasAccusationAudit || !first.HasHumanMeetingRule {
		t.Fatalf("expected accusation audit & human rule true: %+v", first)
	}
	if first.CalibratedQuestionCount < 4 {
		t.Fatalf("expected >= 4 calibrated questions, got %d", first.CalibratedQuestionCount)
	}
	if first.HubjectBlackSwanCount < 3 {
		t.Fatalf("expected >= 3 Hubject black swans, got %d", first.HubjectBlackSwanCount)
	}
	if first.GireveBlackSwanCount < 3 {
		t.Fatalf("expected >= 3 GIREVE black swans, got %d", first.GireveBlackSwanCount)
	}

	second, err := Validate(strings.NewReader(validHubNegotiationMarkdown()))
	if err != nil {
		t.Fatalf("unexpected error on second run: %v", err)
	}
	if first.CalibratedQuestionCount != second.CalibratedQuestionCount ||
		first.HubjectBlackSwanCount != second.HubjectBlackSwanCount ||
		first.GireveBlackSwanCount != second.GireveBlackSwanCount ||
		first.PreciseFinalSample != second.PreciseFinalSample ||
		len(first.Errors) != len(second.Errors) {
		t.Fatalf("validation output is not deterministic: first=%+v second=%+v", first, second)
	}
}

func TestValidateRejectsViolationsFailClosed(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(string) string
		wantErr string
	}{
		{
			name: "missing 65 percent Ackerman step",
			mutate: func(s string) string {
				s = strings.ReplaceAll(s, "65%", "60%")
				return strings.ReplaceAll(s, "0.6500", "0.6000")
			},
			wantErr: "ackerman",
		},
		{
			name: "missing 85 percent Ackerman step",
			mutate: func(s string) string {
				s = strings.ReplaceAll(s, "85%", "80%")
				return strings.ReplaceAll(s, "0.8500", "0.8000")
			},
			wantErr: "ackerman",
		},
		{
			name: "missing 95 percent Ackerman step",
			mutate: func(s string) string {
				s = strings.ReplaceAll(s, "95%", "90%")
				return strings.ReplaceAll(s, "0.9500", "0.9000")
			},
			wantErr: "ackerman",
		},
		{
			name: "round final number instead of precise non-round number",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "997.35", "1000.00")
			},
			wantErr: "precise",
		},
		{
			name: "missing K6 public-repo redaction guard",
			mutate: func(s string) string {
				s = strings.ReplaceAll(s, "Public repository note", "Internal note")
				s = strings.ReplaceAll(s, "never publishes the actual K6", "lists K6")
				return strings.ReplaceAll(s, "private working file", "table")
			},
			wantErr: "redaction",
		},
		{
			name: "leaked concrete EUR K6 ceiling amount",
			mutate: func(s string) string {
				return s + "\nActual K6 ceiling is EUR 24,850 for year 1.\n"
			},
			wantErr: "confidential k6",
		},
		{
			name: "missing pilot reference non-cash term",
			mutate: func(s string) string {
				s = strings.ReplaceAll(s, "Pilot Reference", "General Goodwill")
				return strings.ReplaceAll(s, "pilot reference", "goodwill")
			},
			wantErr: "pilot reference",
		},
		{
			name: "missing Plug&Charge volume non-cash term",
			mutate: func(s string) string {
				s = strings.ReplaceAll(s, "Plug&Charge Volume", "Standard Sessions")
				s = strings.ReplaceAll(s, "Plug&Charge session volume", "standard traffic")
				return strings.ReplaceAll(s, "Plug&Charge (ADR-0003) corridor test and ramp-up session volume", "standard traffic")
			},
			wantErr: "plug&charge volume",
		},
		{
			name: "missing KVKK clause non-cash term",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "KVKK", "Privacy")
			},
			wantErr: "kvkk",
		},
		{
			name: "missing term <= 12 months non-cash term",
			mutate: func(s string) string {
				s = strings.ReplaceAll(s, "<= 12 months", "24 months")
				s = strings.ReplaceAll(s, "12 months", "24 months")
				return strings.ReplaceAll(s, "12-month", "24-month")
			},
			wantErr: "12 months",
		},
		{
			name: "term exceeds 12 months",
			mutate: func(s string) string {
				return s + "\nFallback commitment: initial contract term of 24 months minimum.\n"
			},
			wantErr: "exceeds 12 months",
		},
		{
			name: "missing required accusation audit phrase",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "a Turkish start-up with almost no CPOs on your hub", "a new entrant")
			},
			wantErr: "accusation audit",
		},
		{
			name: "insufficient calibrated questions",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "?", ".")
			},
			wantErr: "calibrated questions",
		},
		{
			name: "fewer than three Hubject black swans",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "3. **HBJ-BS-3", "Removed HBJ item:")
			},
			wantErr: "hubject black swans",
		},
		{
			name: "fewer than three GIREVE black swans",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "3. **GIR-BS-3", "Removed GIR item:")
			},
			wantErr: "gireve black swans",
		},
		{
			name: "missing human runs meetings governance rule",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "Human runs the meetings", "Autonomous agent negotiates")
			},
			wantErr: "human",
		},
		{
			name: "leaked email address",
			mutate: func(s string) string {
				return s + "\nContact: bizdev@example.com\n"
			},
			wantErr: "e-mail",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := Validate(strings.NewReader(tc.mutate(validHubNegotiationMarkdown())))
			if err != nil {
				t.Fatalf("unexpected io error: %v", err)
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

func TestValidateFileAndRepoDocument(t *testing.T) {
	if _, err := ValidateFile(filepath.Join(t.TempDir(), "missing.md")); err == nil {
		t.Fatalf("expected error for missing file")
	}

	tmp := filepath.Join(t.TempDir(), "empty.md")
	if err := os.WriteFile(tmp, []byte("   \n"), 0o600); err != nil {
		t.Fatalf("write empty: %v", err)
	}
	if _, err := ValidateFile(tmp); err == nil {
		t.Fatalf("expected error for empty markdown file")
	}

	repoDoc := filepath.Join("..", "..", "..", "docs", "pilot", "plt-28-hubject-gireve-negotiation-one-sheet.md")
	res, err := ValidateFile(repoDoc)
	if err != nil {
		t.Fatalf("ValidateFile(%s) failed: %v", repoDoc, err)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("repo doc validation errors: %v", res.Errors)
	}
}

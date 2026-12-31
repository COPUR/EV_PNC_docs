package cpoloi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validPackMarkdown() string {
	return `# PLT-16 (P0-10): CPO Negotiation One-Sheet and Pilot LOI Template

- Card: PLT-16 (P0-10)
- UseCaseId: UC-PLT-23
- FeatureSetId: PLT-FS-09
- FeatureId: PLT-F26

## Human-Led Meeting Governance

Human runs the meetings: the BizDev lead conducts all live CPO conversations, commercial negotiations, and LOI execution. AI agents only prepare drafts and validate completeness.

## 1. Accusation Audit

- Core objection addressed: "you will steal our customers"
- Positioning: incremental corridor and off-peak demand, never replacing the CPO's own app or direct card relationship.

## 2. Calibrated Questions

1. How do you currently see peak-weekend congestion affecting customer satisfaction along your corridor DC sites?
2. What would make an incremental roaming and navigation partner clearly additive to your direct app rather than competitive?
3. How can we structure a low-friction 90-day pilot so your operations team stays fully in control?

## 3. Non-Cash Terms

### Data
- Aggregated, anonymized corridor demand, queue, and power-sharing telemetry (KVKK-compliant, zero driver PII).

### Utilization
- Off-peak and congestion-diverted corridor traffic routed to under-utilized DC bays across M and A1-A4.

### Marketing
- Co-branded corridor pilot visibility, verified reliability badges, and tourist/guest-flow discovery with CPO brand attribution.

## 4. Non-Binding Pilot Letter of Intent (LOI) Template

### Parties and Purpose
- Non-binding Letter of Intent between Platform Operator and Charge Point Operator (CPO).

### Corridor Pilot Scope
- Istanbul-Bodrum corridor (M + A1..A4), OCPI 2.2.1 live status and CDR exchange, optional ISO 15118-2 PnC scope.

### Non-Cash Value Exchange
- Data, utilization, and marketing commitments summarized above; no cash exclusivity fee.

### Governance, KVKK, and Non-Binding Status
- Non-exclusive, revocable, KVKK-compliant, and executed only by authorized human representatives.
`
}

func TestValidateValidPackPassesAndIsDeterministic(t *testing.T) {
	first, err := Validate(strings.NewReader(validPackMarkdown()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(first.Errors) != 0 {
		t.Fatalf("expected 0 errors, got %v", first.Errors)
	}
	if first.CalibratedQuestionCount < 3 {
		t.Fatalf("expected >= 3 calibrated questions, got %d", first.CalibratedQuestionCount)
	}
	if !first.HasAccusationAudit || !first.HasLOITemplate || !first.HasHumanMeetingRule {
		t.Fatalf("expected all core flags true: %+v", first)
	}

	second, err := Validate(strings.NewReader(validPackMarkdown()))
	if err != nil {
		t.Fatalf("unexpected error on second run: %v", err)
	}
	if first.CalibratedQuestionCount != second.CalibratedQuestionCount || len(first.Errors) != len(second.Errors) {
		t.Fatalf("validation output is not deterministic")
	}
}

func TestValidateRejectsMissingRequiredSectionsAndPrivateContacts(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(string) string
		wantErr string
	}{
		{
			name: "missing accusation audit objection",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "you will steal our customers", "generic objection")
			},
			wantErr: "accusation audit",
		},
		{
			name: "missing data non-cash term",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "### Data", "### Other")
			},
			wantErr: "data",
		},
		{
			name: "missing utilization non-cash term",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "### Utilization", "### Other")
			},
			wantErr: "utilization",
		},
		{
			name: "missing marketing non-cash term",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "### Marketing", "### Other")
			},
			wantErr: "marketing",
		},
		{
			name: "missing calibrated questions",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "?", ".")
			},
			wantErr: "calibrated questions",
		},
		{
			name: "missing LOI template",
			mutate: func(s string) string {
				s = strings.ReplaceAll(s, "Letter of Intent", "Summary")
				return strings.ReplaceAll(s, "LOI", "Summary")
			},
			wantErr: "LOI template",
		},
		{
			name: "missing human runs meetings rule",
			mutate: func(s string) string {
				return strings.ReplaceAll(s, "Human runs the meetings", "Automated outreach")
			},
			wantErr: "human",
		},
		{
			name: "leaked email contact in public doc",
			mutate: func(s string) string {
				return s + "\nContact: person@example.com\n"
			},
			wantErr: "e-mail",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := Validate(strings.NewReader(tc.mutate(validPackMarkdown())))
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

	repoDoc := filepath.Join("..", "..", "..", "docs", "pilot", "plt-16-cpo-negotiation-one-sheet-and-loi.md")
	res, err := ValidateFile(repoDoc)
	if err != nil {
		t.Fatalf("ValidateFile(%s) failed: %v", repoDoc, err)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("repo doc validation errors: %v", res.Errors)
	}
}

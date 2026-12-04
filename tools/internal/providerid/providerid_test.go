package providerid

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRealTR03EvidenceRegisterValidAndPending(t *testing.T) {
	path := filepath.Join("..", "..", "..", "docs", "compliance", "tr-03-evidence.csv")
	res, err := ValidateEvidenceFile(path)
	if err != nil {
		t.Fatalf("ValidateEvidenceFile(%s): %v", path, err)
	}
	if len(res.Rows) != 4 {
		t.Fatalf("expected 4 acceptance-criterion rows, got %d", len(res.Rows))
	}
	if len(res.Errors) > 0 {
		t.Fatalf("unexpected validation errors on real tr-03-evidence.csv: %v", res.Errors)
	}
	if res.GateK5Ready {
		t.Fatalf("real tr-03-evidence.csv must not report GateK5Ready=true while external replies are pending")
	}
	if res.ConfirmedPartyID != "" {
		t.Fatalf("expected empty ConfirmedPartyID while pending, got %q", res.ConfirmedPartyID)
	}
}

func TestValidateTRProviderID(t *testing.T) {
	derived, err := ValidateTRProviderID("TR", "EVX")
	if err != nil {
		t.Fatalf("expected valid TR/EVX, got error: %v", err)
	}
	if derived.CountryCode != "TR" ||
		derived.OCPIPartyID != "EVX" ||
		derived.OICPProviderID != "TR-EVX" ||
		derived.EMAIDPrefixCompact != "TREVX" ||
		derived.EMAIDPrefixHyphenated != "TR-EVX" {
		t.Fatalf("unexpected derived identifiers: %+v", derived)
	}
	if len(derived.Warnings) != 0 {
		t.Fatalf("expected no ambiguity warnings for EVX, got %v", derived.Warnings)
	}

	ambig, err := ValidateTRProviderID("TR", "O1X")
	if err != nil {
		t.Fatalf("expected O1X to be structurally valid with warnings, got error: %v", err)
	}
	if len(ambig.Warnings) != 2 {
		t.Fatalf("expected 2 ambiguity warnings for O1X, got %v", ambig.Warnings)
	}

	invalidCases := []struct {
		cc  string
		pid string
	}{
		{"DE", "EVX"},
		{"tr", "EVX"},
		{"TR", "evx"},
		{"TR", "EV"},
		{"TR", "EVXX"},
		{"TR", "EV-"},
		{"TR", "EVŞ"},
		{"TR", ""},
	}
	for _, tc := range invalidCases {
		if _, err := ValidateTRProviderID(tc.cc, tc.pid); err == nil {
			t.Errorf("expected ValidateTRProviderID(%q, %q) to fail", tc.cc, tc.pid)
		}
	}
}

func TestValidateEMAIDPrefixMatch(t *testing.T) {
	validEMAIDs := []string{
		"TREVXC12345678",
		"TREVXC123456789",
		"TR-EVX-C12345678",
		"TR-EVX-C12345678-9",
	}
	for _, emaid := range validEMAIDs {
		if err := ValidateEMAIDPrefixMatch(emaid, "TR", "EVX"); err != nil {
			t.Errorf("expected %q to match TR/EVX, got error: %v", emaid, err)
		}
	}

	invalidCases := []struct {
		emaid string
		cc    string
		pid   string
	}{
		{"TRZESC12345678", "TR", "EVX"},   // prefix mismatch
		{"TR-EVX-SHORT", "TR", "EVX"},     // malformed instance length
		{"tr-evx-c12345678", "TR", "EVX"}, // lowercase rejected
		{"TR-EVXC12345678", "TR", "EVX"},  // mixed separator rejected
		{"TREVX-C12345678", "TR", "EVX"},  // mixed separator rejected
		{"TREVXC12345678-9", "TR", "EVX"}, // mixed check-digit separator rejected
		{"TREVXC12345678", "DE", "EVX"},   // invalid country code
		{"TREVXC12345678", "TR", "BAD!"},  // invalid party id
	}
	for _, tc := range invalidCases {
		if err := ValidateEMAIDPrefixMatch(tc.emaid, tc.cc, tc.pid); err == nil {
			t.Errorf("expected ValidateEMAIDPrefixMatch(%q, %q, %q) to fail", tc.emaid, tc.cc, tc.pid)
		}
	}
}

func TestValidateEvidenceGateK5PassPaths(t *testing.T) {
	cases := []struct {
		name string
		csv  string
	}{
		{
			name: "EPDK national scheme plus Hubject uniqueness",
			csv: strings.Join([]string{
				"check_id,criterion,authority,country_code,candidate_party_id,status,evidence_label,evidence_ref,owner,updated_date",
				"AC-1-EPDK,EPDK,EPDK,TR,EVX,confirmed,F,PO-ARCHIVE-2026-12-04-EPDK,PO / Legal,2026-12-04",
				"AC-1-EVROAMING,EVRoaming,EVRoaming Foundation,TR,EVX,not_applicable,F,PO-ARCHIVE-2026-12-04-EPDK,PO / Compliance,2026-12-04",
				"AC-2-HUBJECT,Hubject,Hubject,TR,EVX,confirmed,F,PO-ARCHIVE-2026-12-04-HUBJECT,PO / BD,2026-12-04",
				"AC-3-GIREVE,GIREVE,GIREVE,TR,EVX,not_applicable,F,PO-ARCHIVE-2026-12-04-EPDK,PO / BD,2026-12-04",
			}, "\n"),
		},
		{
			name: "GIREVE fallback issuance plus Hubject uniqueness",
			csv: strings.Join([]string{
				"check_id,criterion,authority,country_code,candidate_party_id,status,evidence_label,evidence_ref,owner,updated_date",
				"AC-1-EPDK,EPDK,EPDK,TR,,not_applicable,F,PO-ARCHIVE-2026-12-04-EPDK-NO-SCHEME,PO / Legal,2026-12-04",
				"AC-1-EVROAMING,EVRoaming,EVRoaming Foundation,TR,,not_applicable,F,PO-ARCHIVE-2026-12-04-EVROAMING-NONE,PO / Compliance,2026-12-04",
				"AC-2-HUBJECT,Hubject,Hubject,TR,EVX,confirmed,F,PO-ARCHIVE-2026-12-04-HUBJECT,PO / BD,2026-12-04",
				"AC-3-GIREVE,GIREVE,GIREVE,TR,EVX,confirmed,F,PO-ARCHIVE-2026-12-04-GIREVE,PO / BD,2026-12-04",
			}, "\n"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := ValidateEvidenceReader(strings.NewReader(tc.csv))
			if err != nil {
				t.Fatalf("ValidateEvidenceReader error: %v", err)
			}
			if len(res.Errors) != 0 {
				t.Fatalf("expected 0 errors, got %v", res.Errors)
			}
			if !res.GateK5Ready || res.ConfirmedPartyID != "EVX" {
				t.Fatalf("expected GateK5Ready=true with EVX, got ready=%v id=%q", res.GateK5Ready, res.ConfirmedPartyID)
			}
		})
	}
}

func TestValidateEvidenceRejectsFabricationAndConflicts(t *testing.T) {
	badCSV := strings.Join([]string{
		"check_id,criterion,authority,country_code,candidate_party_id,status,evidence_label,evidence_ref,owner,updated_date",
		"AC-1-EPDK,EPDK,EPDK,TR,EVX,confirmed,U,none,PO / Legal,2026-12-03",
		"AC-1-EVROAMING,EVRoaming,EVRoaming Foundation,TR,O1X,confirmed,F,REF-1,PO / Compliance,2026-12-03",
		"AC-2-HUBJECT,Hubject,Hubject,TR,EVY,confirmed,F,REF-2,PO / BD,2026-12-03",
		"AC-3-GIREVE,GIREVE,GIREVE,TR,,confirmed,F,REF-3,PO / BD,bad-date",
	}, "\n")

	res, err := ValidateEvidenceReader(strings.NewReader(badCSV))
	if err != nil {
		t.Fatalf("ValidateEvidenceReader error: %v", err)
	}
	if res.GateK5Ready {
		t.Fatalf("expected GateK5Ready=false on invalid/conflicting evidence")
	}
	for _, want := range []string{
		`evidence_label "F"`,
		"non-empty evidence_ref",
		"requires candidate_party_id",
		"invalid updated_date",
		"conflicting confirmed party_id",
	} {
		assertContains(t, res.Errors, want)
	}
	if len(res.Warnings) == 0 {
		t.Fatalf("expected ambiguity warnings for O1X")
	}
}

func TestValidateEvidenceSchemaErrors(t *testing.T) {
	if _, err := ValidateEvidenceFile("does-not-exist.csv"); err == nil {
		t.Fatalf("expected error for missing file")
	}

	missingColCSV := "check_id,criterion\nAC-1-EPDK,EPDK\n"
	if _, err := ValidateEvidenceReader(strings.NewReader(missingColCSV)); err == nil {
		t.Fatalf("expected error for missing required columns")
	}

	emptyDataCSV := "check_id,criterion,authority,country_code,candidate_party_id,status,evidence_label,evidence_ref,owner,updated_date\n"
	resEmpty, err := ValidateEvidenceReader(strings.NewReader(emptyDataCSV))
	if err != nil {
		t.Fatalf("unexpected reader error: %v", err)
	}
	assertContains(t, resEmpty.Errors, "no data rows")

	dupAndBadRows := strings.Join([]string{
		"check_id,criterion,authority,country_code,candidate_party_id,status,evidence_label,evidence_ref,owner,updated_date",
		",Empty,EPDK,TR,,pending,U,none,PO,2026-12-03",
		"AC-1-EPDK,EPDK,EPDK,DE,bad,bogus,Z,none,PO,2026-12-03",
		"AC-1-EPDK,Dup,EPDK,TR,,not_applicable,F,none,PO,2026-12-03",
		"AC-9-UNKNOWN,Unknown,Other,TR,,pending,U,none,PO,2026-12-03",
	}, "\n")
	resBad, err := ValidateEvidenceReader(strings.NewReader(dupAndBadRows))
	if err != nil {
		t.Fatalf("unexpected reader error: %v", err)
	}
	for _, want := range []string{
		"empty check_id",
		`unknown check_id "AC-9-UNKNOWN"`,
		"duplicate check_id",
		`country_code must be "TR"`,
		`party_id "bad" must match`,
		"invalid status",
		"invalid evidence_label",
		`evidence_label "F" requires non-empty evidence_ref`,
		"missing required check_id",
	} {
		assertContains(t, resBad.Errors, want)
	}
}

func assertContains(t *testing.T, items []string, substr string) {
	t.Helper()
	for _, item := range items {
		if strings.Contains(item, substr) {
			return
		}
	}
	t.Fatalf("expected an item containing %q, got %v", substr, items)
}

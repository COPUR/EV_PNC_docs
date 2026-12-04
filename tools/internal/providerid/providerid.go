// Package providerid validates Türkiye (TR) OCPI party IDs, OICP ProviderIDs,
// ISO 15118-2 EMAID prefixes, and the TR-03 / Gate K5 evidence register.
package providerid

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

const (
	// TRCountryCode is the ISO 3166-1 alpha-2 country code for Türkiye.
	TRCountryCode = "TR"

	CheckAC1EPDK      = "AC-1-EPDK"
	CheckAC1EVRoaming = "AC-1-EVROAMING"
	CheckAC2Hubject   = "AC-2-HUBJECT"
	CheckAC3GIREVE    = "AC-3-GIREVE"
)

var (
	rePartyID         = regexp.MustCompile(`^[A-Z0-9]{3}$`)
	reEMAIDCompact    = regexp.MustCompile(`^[A-Z]{2}[A-Z0-9]{3}[A-Z0-9]{9}[A-Z0-9]?$`)
	reEMAIDHyphenated = regexp.MustCompile(`^[A-Z]{2}-[A-Z0-9]{3}-[A-Z0-9]{9}(-[A-Z0-9])?$`)
	reDateISO         = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

	validStatuses = map[string]bool{
		"pending":        true,
		"in_review":      true,
		"confirmed":      true,
		"rejected":       true,
		"not_applicable": true,
	}

	validLabels = map[string]bool{
		"F": true,
		"K": true,
		"I": true,
		"U": true,
	}

	requiredCheckIDs = []string{
		CheckAC1EPDK,
		CheckAC1EVRoaming,
		CheckAC2Hubject,
		CheckAC3GIREVE,
	}

	knownCheckIDs = map[string]bool{
		CheckAC1EPDK:      true,
		CheckAC1EVRoaming: true,
		CheckAC2Hubject:   true,
		CheckAC3GIREVE:    true,
	}
)

// DerivedIdentifiers holds the canonical OCPI, OICP, and ISO 15118-2 EMAID
// prefix representations derived from TR + a 3-character provider ID.
type DerivedIdentifiers struct {
	CountryCode           string
	OCPIPartyID           string
	OICPProviderID        string
	EMAIDPrefixCompact    string
	EMAIDPrefixHyphenated string
	Warnings              []string
}

// ValidateTRProviderID validates a Türkiye (TR) country code and 3-character
// uppercase ASCII alphanumeric provider ID, returning canonical derived IDs.
func ValidateTRProviderID(countryCode, partyID string) (DerivedIdentifiers, error) {
	if countryCode != TRCountryCode {
		return DerivedIdentifiers{}, fmt.Errorf("country_code must be %q (ISO 3166-1 alpha-2 for Türkiye), got %q", TRCountryCode, countryCode)
	}
	if !rePartyID.MatchString(partyID) {
		return DerivedIdentifiers{}, fmt.Errorf("party_id %q must match ^[A-Z0-9]{3}$ (3 uppercase ASCII alphanumeric characters)", partyID)
	}

	var warnings []string
	if strings.ContainsAny(partyID, "0O") {
		warnings = append(warnings, fmt.Sprintf("party_id %q contains visually ambiguous character '0' or 'O'", partyID))
	}
	if strings.ContainsAny(partyID, "1I") {
		warnings = append(warnings, fmt.Sprintf("party_id %q contains visually ambiguous character '1' or 'I'", partyID))
	}

	return DerivedIdentifiers{
		CountryCode:           TRCountryCode,
		OCPIPartyID:           partyID,
		OICPProviderID:        TRCountryCode + "-" + partyID,
		EMAIDPrefixCompact:    TRCountryCode + partyID,
		EMAIDPrefixHyphenated: TRCountryCode + "-" + partyID,
		Warnings:              warnings,
	}, nil
}

// ValidateEMAIDPrefixMatch checks that emaid conforms to ISO 15118-2 Annex H
// syntax and begins with the expected TR + 3-character provider ID prefix.
func ValidateEMAIDPrefixMatch(emaid, expectedCountryCode, expectedPartyID string) error {
	derived, err := ValidateTRProviderID(expectedCountryCode, expectedPartyID)
	if err != nil {
		return err
	}
	if !reEMAIDCompact.MatchString(emaid) && !reEMAIDHyphenated.MatchString(emaid) {
		return fmt.Errorf("emaid %q does not match ISO 15118-2 Annex H format (compact or consistently hyphenated)", emaid)
	}
	compact := strings.ReplaceAll(emaid, "-", "")
	if !strings.HasPrefix(compact, derived.EMAIDPrefixCompact) {
		return fmt.Errorf("emaid %q has prefix %q, expected %q", emaid, compact[:5], derived.EMAIDPrefixCompact)
	}
	return nil
}

// EvidenceRow represents one acceptance-criterion row in tr-03-evidence.csv.
type EvidenceRow struct {
	Line             int
	CheckID          string
	Criterion        string
	Authority        string
	CountryCode      string
	CandidatePartyID string
	Status           string
	EvidenceLabel    string
	EvidenceRef      string
	Owner            string
	UpdatedDate      string
}

// EvidenceResult summarizes TR-03 / Gate K5 evidence validation.
type EvidenceResult struct {
	Rows             []EvidenceRow
	Errors           []string
	Warnings         []string
	GateK5Ready      bool
	ConfirmedPartyID string
}

// ValidateEvidenceFile loads a TR-03 evidence CSV file and validates its integrity
// and Gate K5 readiness.
func ValidateEvidenceFile(path string) (EvidenceResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return EvidenceResult{}, fmt.Errorf("open evidence csv %s: %w", path, err)
	}
	defer f.Close()
	return ValidateEvidenceReader(f)
}

// ValidateEvidenceReader parses TR-03 evidence CSV data and evaluates Gate K5 rules.
func ValidateEvidenceReader(r io.Reader) (EvidenceResult, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1
	records, err := cr.ReadAll()
	if err != nil {
		return EvidenceResult{}, fmt.Errorf("parse evidence csv: %w", err)
	}
	if len(records) < 2 {
		return EvidenceResult{Errors: []string{"evidence register contains no data rows"}}, nil
	}

	idx := map[string]int{}
	for i, col := range records[0] {
		idx[strings.TrimSpace(strings.ToLower(col))] = i
	}
	requiredCols := []string{
		"check_id",
		"criterion",
		"authority",
		"country_code",
		"candidate_party_id",
		"status",
		"evidence_label",
		"evidence_ref",
		"owner",
		"updated_date",
	}
	for _, col := range requiredCols {
		if _, ok := idx[col]; !ok {
			return EvidenceResult{}, fmt.Errorf("missing required column %q", col)
		}
	}

	get := func(rec []string, col string) string {
		pos, ok := idx[col]
		if !ok || pos >= len(rec) {
			return ""
		}
		return strings.TrimSpace(rec[pos])
	}

	var rows []EvidenceRow
	for i, rec := range records[1:] {
		if len(rec) == 0 {
			continue
		}
		rows = append(rows, EvidenceRow{
			Line:             i + 2,
			CheckID:          get(rec, "check_id"),
			Criterion:        get(rec, "criterion"),
			Authority:        get(rec, "authority"),
			CountryCode:      get(rec, "country_code"),
			CandidatePartyID: get(rec, "candidate_party_id"),
			Status:           strings.ToLower(get(rec, "status")),
			EvidenceLabel:    strings.ToUpper(get(rec, "evidence_label")),
			EvidenceRef:      get(rec, "evidence_ref"),
			Owner:            get(rec, "owner"),
			UpdatedDate:      get(rec, "updated_date"),
		})
	}
	return ValidateEvidenceRows(rows), nil
}

// ValidateEvidenceRows enforces schema, anti-fabrication, and Gate K5 readiness rules.
func ValidateEvidenceRows(rows []EvidenceRow) EvidenceResult {
	res := EvidenceResult{Rows: rows}
	byCheck := map[string]EvidenceRow{}
	confirmedIDs := map[string]string{}

	for _, row := range rows {
		if row.CheckID == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d: empty check_id", row.Line))
			continue
		}
		if !knownCheckIDs[row.CheckID] {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d: unknown check_id %q", row.Line, row.CheckID))
		}
		if prev, dup := byCheck[row.CheckID]; dup {
			res.Errors = append(res.Errors, fmt.Sprintf("duplicate check_id %q (lines %d and %d)", row.CheckID, prev.Line, row.Line))
		}
		byCheck[row.CheckID] = row

		if row.CountryCode != TRCountryCode {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: country_code must be %q, got %q", row.CheckID, TRCountryCode, row.CountryCode))
		}
		if !validStatuses[row.Status] {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid status %q", row.CheckID, row.Status))
		}
		if !validLabels[row.EvidenceLabel] {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid evidence_label %q", row.CheckID, row.EvidenceLabel))
		}
		if !reDateISO.MatchString(row.UpdatedDate) {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid updated_date %q (expected YYYY-MM-DD)", row.CheckID, row.UpdatedDate))
		}

		if row.CandidatePartyID != "" {
			derived, err := ValidateTRProviderID(TRCountryCode, row.CandidatePartyID)
			if err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: %v", row.CheckID, err))
			} else {
				for _, w := range derived.Warnings {
					res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %s", row.CheckID, w))
				}
			}
		}

		missingEvidenceRef := row.EvidenceRef == "" || strings.EqualFold(row.EvidenceRef, "none")
		if row.EvidenceLabel == "F" && missingEvidenceRef {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: evidence_label \"F\" requires non-empty evidence_ref", row.CheckID))
		}

		if row.Status == "confirmed" {
			if row.EvidenceLabel != "F" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: confirmed status requires evidence_label \"F\", got %q", row.CheckID, row.EvidenceLabel))
			}
			if missingEvidenceRef && row.EvidenceLabel != "F" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: confirmed status requires non-empty evidence_ref", row.CheckID))
			}
			if row.CandidatePartyID == "" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: confirmed status requires candidate_party_id", row.CheckID))
			} else {
				confirmedIDs[row.CheckID] = row.CandidatePartyID
			}
		}
	}

	for _, reqID := range requiredCheckIDs {
		if _, ok := byCheck[reqID]; !ok {
			res.Errors = append(res.Errors, fmt.Sprintf("missing required check_id %q", reqID))
		}
	}

	// Cross-authority consistency across all confirmed checks.
	var agreedID string
	for _, checkID := range requiredCheckIDs {
		pid, ok := confirmedIDs[checkID]
		if !ok {
			continue
		}
		if agreedID == "" {
			agreedID = pid
		} else if pid != agreedID {
			res.Errors = append(res.Errors, fmt.Sprintf("conflicting confirmed party_id: %s has %q, expected %q", checkID, pid, agreedID))
		}
	}

	hubjectConfirmed := byCheck[CheckAC2Hubject].Status == "confirmed"
	authorityConfirmed := byCheck[CheckAC1EPDK].Status == "confirmed" ||
		byCheck[CheckAC1EVRoaming].Status == "confirmed" ||
		byCheck[CheckAC3GIREVE].Status == "confirmed"

	if len(res.Errors) == 0 && hubjectConfirmed && authorityConfirmed && agreedID != "" {
		res.GateK5Ready = true
		res.ConfirmedPartyID = agreedID
	}

	return res
}

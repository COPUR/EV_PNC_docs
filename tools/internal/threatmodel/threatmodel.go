// Package threatmodel validates the PLT-38 (P1-15) STRIDE threat model register
// and companion Markdown specification covering driver edge OIDC/BFF, bilateral
// OCPI 2.2.1, hub mTLS identities, the KVKK consent gate, the TR-18 key vault,
// and PSP payment flows.
package threatmodel

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

const (
	BoundaryDriverEdge   = "TB-01-DRIVER-EDGE"
	BoundaryOCPICPO      = "TB-02-OCPI-CPO"
	BoundaryHubMTLS      = "TB-03-HUB-MTLS"
	BoundaryConsentGate  = "TB-04-CONSENT-GATE"
	BoundaryKeyVaultTR18 = "TB5_VAULT"
	BoundaryPaymentsPSP  = "TB-06-PAYMENTS-PSP"
)

var (
	reThreatID = regexp.MustCompile(`^TM-\d{2,3}$`)
	reCardKey  = regexp.MustCompile(`^[A-Z][A-Z0-9]*-\d+$`)
	reDate     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	reEmail    = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)

	requiredColumns = []string{
		"threat_id",
		"trust_boundary",
		"stride_category",
		"severity",
		"mitigation_card",
		"asset_or_flow",
		"threat_summary",
		"mitigation_control",
		"tr18_or_gate_ref",
		"po_review_status",
		"po_review_ref",
		"owner_role",
		"updated_date",
	}

	requiredBoundaries = []string{
		BoundaryDriverEdge,
		BoundaryOCPICPO,
		BoundaryHubMTLS,
		BoundaryConsentGate,
		BoundaryKeyVaultTR18,
		BoundaryPaymentsPSP,
	}

	knownBoundaries = map[string]bool{
		BoundaryDriverEdge:   true,
		BoundaryOCPICPO:      true,
		BoundaryHubMTLS:      true,
		BoundaryConsentGate:  true,
		BoundaryKeyVaultTR18: true,
		BoundaryPaymentsPSP:  true,
	}

	allSTRIDE = []string{"S", "T", "R", "I", "D", "E"}

	validSTRIDE = map[string]bool{
		"S": true, "T": true, "R": true, "I": true, "D": true, "E": true,
	}

	validSeverities = map[string]bool{
		"critical": true, "high": true, "medium": true, "low": true,
	}

	validPOReviewStatuses = map[string]bool{
		"pending_po_review": true,
		"po_reviewed":       true,
	}

	requiredSpecTokens = []string{
		"PLT-38",
		"UC-PLT-39",
		"PLT-FS-08",
		"PLT-F47",
		"TR-18",
		BoundaryDriverEdge,
		BoundaryOCPICPO,
		BoundaryHubMTLS,
		BoundaryConsentGate,
		BoundaryKeyVaultTR18,
		BoundaryPaymentsPSP,
		"mTLS",
		"Consent Gate",
		"Key Vault",
	}
)

// Row represents one canonical STRIDE threat register row.
type Row struct {
	Line              int
	ThreatID          string
	TrustBoundary     string
	STRIDECategory    string
	Severity          string
	MitigationCard    string
	AssetOrFlow       string
	ThreatSummary     string
	MitigationControl string
	TR18OrGateRef     string
	POReviewStatus    string
	POReviewRef       string
	OwnerRole         string
	UpdatedDate       string
}

// ValidationResult summarizes STRIDE register & Markdown specification checks.
type ValidationResult struct {
	Rows             []Row
	Errors           []string
	HighRiskCount    int
	POReviewComplete bool
}

// ValidateFiles reads and validates the STRIDE CSV register and optional Markdown specification.
func ValidateFiles(csvPath, specPath string) (ValidationResult, error) {
	rawCSV, err := os.ReadFile(csvPath)
	if err != nil {
		return ValidationResult{}, fmt.Errorf("read threat csv %s: %w", csvPath, err)
	}
	var specText string
	if strings.TrimSpace(specPath) != "" {
		rawSpec, err := os.ReadFile(specPath)
		if err != nil {
			return ValidationResult{}, fmt.Errorf("read threat spec %s: %w", specPath, err)
		}
		specText = string(rawSpec)
	}
	return ValidateStrings(string(rawCSV), specText), nil
}

// ValidateStrings validates CSV and optional Markdown strings fail-closed.
func ValidateStrings(rawCSV, specText string) ValidationResult {
	var res ValidationResult

	if reEmail.MatchString(rawCSV) {
		res.Errors = append(res.Errors, "CSV contains a personal e-mail address (strict anonymity violation)")
	}
	if specText != "" {
		if reEmail.MatchString(specText) {
			res.Errors = append(res.Errors, "Markdown specification contains a personal e-mail address (strict anonymity violation)")
		}
		for _, tok := range requiredSpecTokens {
			if !strings.Contains(specText, tok) {
				res.Errors = append(res.Errors, fmt.Sprintf("Markdown specification missing required token %q", tok))
			}
		}
	}

	r := csv.NewReader(strings.NewReader(rawCSV))
	r.FieldsPerRecord = -1
	hdr, err := r.Read()
	if err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("read CSV header: %v", err))
		return res
	}
	if !equalSlice(hdr, requiredColumns) {
		res.Errors = append(res.Errors, fmt.Sprintf("invalid CSV header: got %v, want %v", hdr, requiredColumns))
		return res
	}

	seenIDs := map[string]bool{}
	seenBoundaries := map[string]int{}
	seenSTRIDE := map[string]int{}
	hasTR18Ref := false
	allPOReviewed := true

	lineNum := 1
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		lineNum++
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d: CSV parse error: %v", lineNum, err))
			continue
		}
		if len(rec) != len(requiredColumns) {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d: expected %d columns, got %d", lineNum, len(requiredColumns), len(rec)))
			continue
		}

		row := Row{
			Line:              lineNum,
			ThreatID:          strings.TrimSpace(rec[0]),
			TrustBoundary:     strings.TrimSpace(rec[1]),
			STRIDECategory:    strings.TrimSpace(rec[2]),
			Severity:          strings.TrimSpace(rec[3]),
			MitigationCard:    strings.TrimSpace(rec[4]),
			AssetOrFlow:       strings.TrimSpace(rec[5]),
			ThreatSummary:     strings.TrimSpace(rec[6]),
			MitigationControl: strings.TrimSpace(rec[7]),
			TR18OrGateRef:     strings.TrimSpace(rec[8]),
			POReviewStatus:    strings.TrimSpace(rec[9]),
			POReviewRef:       strings.TrimSpace(rec[10]),
			OwnerRole:         strings.TrimSpace(rec[11]),
			UpdatedDate:       strings.TrimSpace(rec[12]),
		}

		if !reThreatID.MatchString(row.ThreatID) {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d: invalid threat_id %q", lineNum, row.ThreatID))
		} else if seenIDs[row.ThreatID] {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d: duplicate threat_id %q", lineNum, row.ThreatID))
		}
		seenIDs[row.ThreatID] = true

		if !knownBoundaries[row.TrustBoundary] {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d: unknown trust_boundary %q", lineNum, row.TrustBoundary))
		} else {
			seenBoundaries[row.TrustBoundary]++
		}

		if !validSTRIDE[row.STRIDECategory] {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d: invalid stride_category %q", lineNum, row.STRIDECategory))
		} else {
			seenSTRIDE[row.STRIDECategory]++
		}

		if !validSeverities[row.Severity] {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d: invalid severity %q", lineNum, row.Severity))
		}
		if row.Severity == "critical" || row.Severity == "high" {
			res.HighRiskCount++
			if !reCardKey.MatchString(row.MitigationCard) {
				res.Errors = append(res.Errors, fmt.Sprintf("line %d (%s): %s risk must link to a valid backlog card (got %q)", lineNum, row.ThreatID, row.Severity, row.MitigationCard))
			}
		} else if row.MitigationCard != "none" && !reCardKey.MatchString(row.MitigationCard) {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d (%s): invalid mitigation_card %q", lineNum, row.ThreatID, row.MitigationCard))
		}

		if row.AssetOrFlow == "" || row.ThreatSummary == "" || row.MitigationControl == "" || row.OwnerRole == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d (%s): asset_or_flow, threat_summary, mitigation_control, and owner_role are required", lineNum, row.ThreatID))
		}
		if row.TR18OrGateRef == "TR-18" {
			hasTR18Ref = true
		}

		if !validPOReviewStatuses[row.POReviewStatus] {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d (%s): invalid po_review_status %q", lineNum, row.ThreatID, row.POReviewStatus))
			allPOReviewed = false
		} else if row.POReviewStatus == "po_reviewed" {
			if row.POReviewRef == "" || strings.EqualFold(row.POReviewRef, "none") {
				res.Errors = append(res.Errors, fmt.Sprintf("line %d (%s): po_reviewed requires non-empty po_review_ref (zero-fabrication rule)", lineNum, row.ThreatID))
				allPOReviewed = false
			}
		} else {
			allPOReviewed = false
		}

		if !reDate.MatchString(row.UpdatedDate) {
			res.Errors = append(res.Errors, fmt.Sprintf("line %d (%s): updated_date must match YYYY-MM-DD (got %q)", lineNum, row.ThreatID, row.UpdatedDate))
		}

		res.Rows = append(res.Rows, row)
	}

	if len(res.Rows) == 0 {
		res.Errors = append(res.Errors, "threat register contains zero rows")
		return res
	}
	for _, b := range requiredBoundaries {
		if seenBoundaries[b] == 0 {
			res.Errors = append(res.Errors, fmt.Sprintf("missing mandatory trust boundary %q", b))
		}
	}
	for _, s := range allSTRIDE {
		if seenSTRIDE[s] == 0 {
			res.Errors = append(res.Errors, fmt.Sprintf("missing STRIDE category %q coverage", s))
		}
	}
	if !hasTR18Ref {
		res.Errors = append(res.Errors, "threat register missing TR-18 key vault reference")
	}

	res.POReviewComplete = allPOReviewed && len(res.Errors) == 0
	return res
}

func equalSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if strings.TrimSpace(a[i]) != b[i] {
			return false
		}
	}
	return true
}

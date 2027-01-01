// Package girevesla validates the TR-28 / PLT-50 GIREVE GTC Annex 1 & Annex 4
// SLA gap analysis, 24/7 Turkish support cover plan, and ECHX operational roles matrix.
package girevesla

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

var (
	requiredDocMarkers = []string{
		"TR-28",
		"PLT-50",
		"Annex 1",
		"Annex 4",
		"Europe/Istanbul",
		"24/7",
		"ADR-0004",
		"## 1. GIREVE GTC Annex 1 & Annex 4 Reading Audit",
		"## 2. Gap Analysis Against 24/7 Turkish Driver Support & Operational Cover Plan",
		"## 3. ECHX (e-clearing.net) Operational Roles Matrix (Phase 5)",
	}

	requiredCSVCols = []string{
		"gap_id",
		"source_annex",
		"epistemic_status",
		"turkish_24x7_requirement",
		"hub_gap",
		"cover_plan",
		"owner_role",
	}

	validEpistemic = map[string]bool{"F": true, "U": true, "F/U": true}
)

// ValidationResult summarizes TR-28 validation checks.
type ValidationResult struct {
	GapCount     int
	HasAnnex1    bool
	HasAnnex4    bool
	HasECHXRoles bool
	Errors       []string
}

// ValidateFiles reads and validates the TR-28 markdown document and CSV gap register.
func ValidateFiles(docPath, csvPath string) (ValidationResult, error) {
	docBytes, err := os.ReadFile(docPath)
	if err != nil {
		return ValidationResult{}, fmt.Errorf("read TR-28 doc %s: %w", docPath, err)
	}
	csvBytes, err := os.ReadFile(csvPath)
	if err != nil {
		return ValidationResult{}, fmt.Errorf("read TR-28 gaps csv %s: %w", csvPath, err)
	}
	return ValidateContent(string(docBytes), string(csvBytes)), nil
}

// ValidateContent checks markdown sections, Annex 1/4 coverage, ECHX roles, and CSV cover plans.
func ValidateContent(docText, csvText string) ValidationResult {
	var res ValidationResult

	for _, marker := range requiredDocMarkers {
		if !strings.Contains(docText, marker) {
			res.Errors = append(res.Errors, fmt.Sprintf("markdown missing required TR-28 marker %q", marker))
		}
	}
	if strings.Contains(docText, "## 3. ECHX (e-clearing.net) Operational Roles Matrix (Phase 5)") {
		res.HasECHXRoles = true
	}

	rows, err := csv.NewReader(strings.NewReader(csvText)).ReadAll()
	if err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("parse gaps CSV: %v", err))
		return res
	}
	if len(rows) < 2 {
		res.Errors = append(res.Errors, "gaps CSV must contain header and at least one gap row")
		return res
	}

	colIdx := map[string]int{}
	for i, c := range rows[0] {
		colIdx[strings.TrimSpace(c)] = i
	}
	missingCols := false
	for _, req := range requiredCSVCols {
		if _, ok := colIdx[req]; !ok {
			res.Errors = append(res.Errors, fmt.Sprintf("gaps CSV missing required column %q", req))
			missingCols = true
		}
	}
	if missingCols {
		return res
	}

	seenIDs := map[string]bool{}
	for idx, row := range rows[1:] {
		lineNo := idx + 2
		gid := strings.TrimSpace(row[colIdx["gap_id"]])
		annex := strings.TrimSpace(row[colIdx["source_annex"]])
		status := strings.TrimSpace(row[colIdx["epistemic_status"]])
		req := strings.TrimSpace(row[colIdx["turkish_24x7_requirement"]])
		gap := strings.TrimSpace(row[colIdx["hub_gap"]])
		cover := strings.TrimSpace(row[colIdx["cover_plan"]])
		owner := strings.TrimSpace(row[colIdx["owner_role"]])

		if gid == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("row %d: gap_id must not be empty", lineNo))
			continue
		}
		if seenIDs[gid] {
			res.Errors = append(res.Errors, fmt.Sprintf("row %d: duplicate gap_id %q", lineNo, gid))
			continue
		}
		seenIDs[gid] = true

		switch annex {
		case "Annex 1":
			res.HasAnnex1 = true
		case "Annex 4":
			res.HasAnnex4 = true
		default:
			res.Errors = append(res.Errors, fmt.Sprintf("%s: source_annex must be 'Annex 1' or 'Annex 4', got %q", gid, annex))
		}
		if !validEpistemic[status] {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid epistemic_status %q (allowed: F, U, F/U)", gid, status))
		}
		if req == "" || gap == "" || cover == "" || owner == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: turkish_24x7_requirement, hub_gap, cover_plan, and owner_role must all be non-empty", gid))
		}
		res.GapCount++
	}

	if !res.HasAnnex1 {
		res.Errors = append(res.Errors, "gaps CSV must include at least one GTC Annex 1 gap")
	}
	if !res.HasAnnex4 {
		res.Errors = append(res.Errors, "gaps CSV must include at least one GTC Annex 4 gap")
	}

	return res
}

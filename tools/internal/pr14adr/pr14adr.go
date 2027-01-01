// Package pr14adr validates the PLT-57 / UC-PLT-18 EV_PNC_docs PR #14
// ADR review resolution dossier, disposition CSV register, ADR index, and
// ADR-0012 Java 25 LTS & DEC-38/DEC-39 governance invariants.
package pr14adr

import (
	"encoding/csv"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	requiredDocMarkers = []string{
		"PLT-57",
		"UC-PLT-18",
		"PLT-F89",
		"COPUR/EV_PNC_docs#14",
		"2c41eaeba412",
		"077a30b6b773",
		"ADR-0012",
		"ADR-0024",
		"ADR-0025",
		"ADR-0026",
		"DEC-38",
		"DEC-39",
		"## 1. PR #14 Review Audit & Supersession Facts",
		"## 2. Hard ADR & DEC Governance Invariants (`UC-PLT-18`)",
	}

	requiredCSVCols = []string{
		"item_id",
		"scope",
		"commit_ref",
		"dec_card",
		"dec_status",
		"disposition",
		"rationale",
		"authority_role",
	}

	validRoles = map[string]bool{
		"product-owner":  true,
		"cicd-agent":     true,
		"platform-agent": true,
	}

	piiEmailRe = regexp.MustCompile(`(?i)[a-z0-9._%+-]+@(?:gmail|yahoo|hotmail|outlook|icloud)\.com`)
)

// ValidationResult summarizes PLT-57 validation checks.
type ValidationResult struct {
	ItemCount    int
	HasCIReviews bool
	HasADR0012   bool
	HasADR0024   bool
	HasADR0025   bool
	Errors       []string
}

// ValidateFiles reads and validates the PLT-57 dossier, CSV register, ADR index, and ADR-0012.
func ValidateFiles(docPath, csvPath, indexPath, adr12Path string) (ValidationResult, error) {
	docBytes, err := os.ReadFile(docPath)
	if err != nil {
		return ValidationResult{}, fmt.Errorf("read PLT-57 doc %s: %w", docPath, err)
	}
	csvBytes, err := os.ReadFile(csvPath)
	if err != nil {
		return ValidationResult{}, fmt.Errorf("read PLT-57 dispositions csv %s: %w", csvPath, err)
	}
	indexBytes, err := os.ReadFile(indexPath)
	if err != nil {
		return ValidationResult{}, fmt.Errorf("read ADR index %s: %w", indexPath, err)
	}
	adr12Bytes, err := os.ReadFile(adr12Path)
	if err != nil {
		return ValidationResult{}, fmt.Errorf("read ADR-0012 %s: %w", adr12Path, err)
	}
	return ValidateContent(string(docBytes), string(csvBytes), string(indexBytes), string(adr12Bytes)), nil
}

// ValidateContent checks completeness, Java 25 LTS preservation, DEC Proposed gating, and strict anonymity.
func ValidateContent(docText, csvText, indexText, adr12Text string) ValidationResult {
	var res ValidationResult

	for _, marker := range requiredDocMarkers {
		if !strings.Contains(docText, marker) {
			res.Errors = append(res.Errors, fmt.Sprintf("markdown missing required PLT-57 marker %q", marker))
		}
	}
	if piiEmailRe.MatchString(docText) || piiEmailRe.MatchString(csvText) {
		res.Errors = append(res.Errors, "personal email address detected in PLT-57 artifacts")
	}

	if !strings.Contains(adr12Text, "Java 25 (LTS") {
		res.Errors = append(res.Errors, "ADR-0012 Decision 1 must preserve 'Java 25 (LTS' consistent with ADR-0026")
	}
	if !strings.Contains(indexText, "ADR-0025 is reserved") && !strings.Contains(indexText, "| [0025]") {
		res.Errors = append(res.Errors, "docs/adr/index.md must explicitly account for ADR-0025 reservation or table row")
	}

	rows, err := csv.NewReader(strings.NewReader(csvText)).ReadAll()
	if err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("parse dispositions CSV: %v", err))
		return res
	}
	if len(rows) < 2 {
		res.Errors = append(res.Errors, "dispositions CSV must contain header and at least one row")
		return res
	}

	colIdx := map[string]int{}
	for i, c := range rows[0] {
		colIdx[strings.TrimSpace(c)] = i
	}
	missingCols := false
	for _, req := range requiredCSVCols {
		if _, ok := colIdx[req]; !ok {
			res.Errors = append(res.Errors, fmt.Sprintf("dispositions CSV missing required column %q", req))
			missingCols = true
		}
	}
	if missingCols {
		return res
	}

	seenIDs := map[string]bool{}
	seenCommits := map[string]bool{}
	for idx, row := range rows[1:] {
		lineNo := idx + 2
		id := strings.TrimSpace(row[colIdx["item_id"]])
		scope := strings.TrimSpace(row[colIdx["scope"]])
		commitRef := strings.TrimSpace(row[colIdx["commit_ref"]])
		decCard := strings.TrimSpace(row[colIdx["dec_card"]])
		decStatus := strings.TrimSpace(row[colIdx["dec_status"]])
		disp := strings.TrimSpace(row[colIdx["disposition"]])
		rationale := strings.TrimSpace(row[colIdx["rationale"]])
		role := strings.TrimSpace(row[colIdx["authority_role"]])

		if id == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("row %d: item_id must not be empty", lineNo))
			continue
		}
		if seenIDs[id] {
			res.Errors = append(res.Errors, fmt.Sprintf("row %d: duplicate item_id %q", lineNo, id))
			continue
		}
		seenIDs[id] = true
		seenCommits[commitRef] = true

		switch scope {
		case "CI-REVIEW":
			// tracked via seenCommits
		case "ADR-0012":
			res.HasADR0012 = true
		case "ADR-0024":
			res.HasADR0024 = true
		case "ADR-0025":
			res.HasADR0025 = true
		case "PILOT-GATE":
			// optional extra scope
		default:
			res.Errors = append(res.Errors, fmt.Sprintf("%s: unsupported scope %q", id, scope))
		}

		if decCard == "DEC-38" || decCard == "DEC-39" {
			if decStatus != "Proposed" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: %s cannot be %q while PR #14 ADR is not accepted on main (must remain Proposed)", id, decCard, decStatus))
			}
		} else if decCard != "NONE" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: unexpected dec_card %q", id, decCard))
		}

		if commitRef == "" || disp == "" || rationale == "" || !validRoles[role] {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: commit_ref, disposition, rationale, and valid authority_role are required", id))
		}
		res.ItemCount++
	}

	if seenCommits["2c41eaeba412"] && seenCommits["077a30b6b773"] {
		res.HasCIReviews = true
	} else {
		res.Errors = append(res.Errors, "dispositions CSV must cover both PR #14 CI-reviewed commits 2c41eaeba412 and 077a30b6b773")
	}
	if !res.HasADR0012 {
		res.Errors = append(res.Errors, "dispositions CSV must include ADR-0012 disposition")
	}
	if !res.HasADR0024 {
		res.Errors = append(res.Errors, "dispositions CSV must include ADR-0024 / DEC-38 disposition")
	}
	if !res.HasADR0025 {
		res.Errors = append(res.Errors, "dispositions CSV must include ADR-0025 / DEC-39 disposition")
	}

	return res
}

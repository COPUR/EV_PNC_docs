// Package eclearing validates the TR-15 / PLT-47 e-clearing.net Phase 5 business outreach
// playbook and the gated technical survey register (Q-EC-01..22).
package eclearing

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

var (
	wave1BusinessIDs = map[string]bool{
		"Q-EC-10": true,
		"Q-EC-11": true,
		"Q-EC-12": true,
		"Q-EC-14": true,
		"Q-EC-15": true,
	}

	requiredDocMarkers = []string{
		"TR-15",
		"PLT-47",
		"ADR-0004",
		"OCPI 2.2.1",
		"## 1. Sequencing & Phase 5 Gate Rule",
		"## 2. Wave 1 — Phase 5 Business Email Draft",
		"## 3. Wave 2 — Gated Technical Survey",
		"after_business_reply",
		"Q-EC-10",
		"Q-EC-11",
		"Q-EC-12",
		"Q-EC-14",
		"Q-EC-15",
	}

	requiredCSVCols = []string{"question_id", "wave", "phase", "gate_condition", "status", "topic"}
)

// ValidationResult summarizes TR-15 outreach and survey register verification.
type ValidationResult struct {
	Wave1BusinessCount  int
	Wave2TechnicalCount int
	Errors              []string
}

// CanDispatchTechnicalSurvey enforces the TR-15 sequencing rule: Wave 2 technical survey
// (Q-EC-01..09, 13, 16..22) may be dispatched only after the Phase 5 business email is sent
// and a business reply has been received.
func CanDispatchTechnicalSurvey(businessEmailSent, businessReplyReceived bool) error {
	if !businessEmailSent {
		return fmt.Errorf("TR-15 gate blocked: Phase 5 business email (Q-EC-10, 11, 12, 14, 15) must be sent first")
	}
	if !businessReplyReceived {
		return fmt.Errorf("TR-15 gate blocked: technical survey (Q-EC-01..09, 13, 16..22) requires business reply first")
	}
	return nil
}

// ValidateFiles reads and validates the TR-15 markdown playbook and CSV question register.
func ValidateFiles(docPath, csvPath string) (ValidationResult, error) {
	docBytes, err := os.ReadFile(docPath)
	if err != nil {
		return ValidationResult{}, fmt.Errorf("read outreach doc %s: %w", docPath, err)
	}
	csvBytes, err := os.ReadFile(csvPath)
	if err != nil {
		return ValidationResult{}, fmt.Errorf("read questions csv %s: %w", csvPath, err)
	}
	return ValidateContent(string(docBytes), string(csvBytes)), nil
}

// ValidateContent checks markdown markers, exact Q-EC-01..22 coverage, and Wave 1/Wave 2 gating.
func ValidateContent(docText, csvText string) ValidationResult {
	var res ValidationResult

	for _, marker := range requiredDocMarkers {
		if !strings.Contains(docText, marker) {
			res.Errors = append(res.Errors, fmt.Sprintf("outreach markdown missing required marker %q", marker))
		}
	}

	rows, err := csv.NewReader(strings.NewReader(csvText)).ReadAll()
	if err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("parse CSV: %v", err))
		return res
	}
	if len(rows) < 2 {
		res.Errors = append(res.Errors, "questions CSV must include header and 22 Q-EC rows")
		return res
	}

	colIdx := map[string]int{}
	for i, c := range rows[0] {
		colIdx[strings.TrimSpace(c)] = i
	}
	for _, req := range requiredCSVCols {
		if _, ok := colIdx[req]; !ok {
			res.Errors = append(res.Errors, fmt.Sprintf("questions CSV missing required column %q", req))
		}
	}
	if len(res.Errors) > 0 && len(colIdx) < len(requiredCSVCols) {
		return res
	}

	expectedIDs := make(map[string]bool, 22)
	for i := 1; i <= 22; i++ {
		expectedIDs[fmt.Sprintf("Q-EC-%02d", i)] = true
	}

	seen := map[string]bool{}
	for lineNo, row := range rows[1:] {
		qid := strings.TrimSpace(row[colIdx["question_id"]])
		wave := strings.TrimSpace(row[colIdx["wave"]])
		phase := strings.TrimSpace(row[colIdx["phase"]])
		gate := strings.TrimSpace(row[colIdx["gate_condition"]])
		topic := strings.TrimSpace(row[colIdx["topic"]])

		if !expectedIDs[qid] {
			res.Errors = append(res.Errors, fmt.Sprintf("row %d: unexpected question_id %q (must be Q-EC-01..Q-EC-22)", lineNo+2, qid))
			continue
		}
		if seen[qid] {
			res.Errors = append(res.Errors, fmt.Sprintf("row %d: duplicate question_id %q", lineNo+2, qid))
			continue
		}
		seen[qid] = true

		if phase != "phase_5" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: phase must be phase_5, got %q", qid, phase))
		}
		if topic == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: topic must not be empty", qid))
		}

		if wave1BusinessIDs[qid] {
			if wave != "wave1_business" || gate != "business_email_first" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: must be wave1_business with gate_condition=business_email_first", qid))
				continue
			}
			res.Wave1BusinessCount++
		} else {
			if wave != "wave2_technical" || gate != "after_business_reply" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: must be wave2_technical with gate_condition=after_business_reply", qid))
				continue
			}
			res.Wave2TechnicalCount++
		}
	}

	for i := 1; i <= 22; i++ {
		qid := fmt.Sprintf("Q-EC-%02d", i)
		if !seen[qid] {
			res.Errors = append(res.Errors, fmt.Sprintf("missing required question %s", qid))
		}
	}

	return res
}

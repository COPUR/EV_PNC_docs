// Package stakeholdersheet validates the PLT-29 EPDK and e-Devlet stakeholder
// engagement one-sheet markdown specification.
package stakeholdersheet

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var reCalibratedQuestion = regexp.MustCompile(`(?m)^\s*-\s+(?:How|What)\b.+\?\s*$`)

// ValidationResult summarizes validated counts for the stakeholder one-sheet.
type ValidationResult struct {
	CalibratedQuestions int
}

// ValidateMarkdown verifies all required PLT-29 sections, traceability IDs,
// accusation audit, needs/fears, offer, and calibrated workshop questions.
func ValidateMarkdown(path string) (ValidationResult, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ValidationResult{}, fmt.Errorf("read stakeholder sheet: %w", err)
	}
	content := string(raw)
	lower := strings.ToLower(content)

	requiredTokens := []string{
		"plt-29",
		"uc-plt-20",
		"plt-fs-08",
		"plt-f38",
		"epdk",
		"e-devlet",
		"accusation audit",
		"private company asks the state to host infrastructure",
		"data quality",
		"liability",
		"build cost",
		"open-source reference implementation",
		"no state build cost",
		"calibrated questions",
	}
	for _, tok := range requiredTokens {
		if !strings.Contains(lower, tok) {
			return ValidationResult{}, fmt.Errorf("stakeholder sheet missing required token %q", tok)
		}
	}

	questions := reCalibratedQuestion.FindAllString(content, -1)
	if len(questions) < 4 {
		return ValidationResult{}, fmt.Errorf("expected at least 4 calibrated questions (How/What ...?), found %d", len(questions))
	}
	return ValidationResult{CalibratedQuestions: len(questions)}, nil
}

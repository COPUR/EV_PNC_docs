// Package cpoloi validates the PLT-16 (P0-10) CPO negotiation one-sheet and
// non-binding Pilot LOI template (docs/pilot/plt-16-cpo-negotiation-one-sheet-and-loi.md).
//
// It fails closed unless the document includes:
//  1. An accusation audit explicitly addressing "you will steal our customers"
//  2. Calibrated open-ended questions (>= 3 questions)
//  3. Non-cash terms covering all three required pillars: data, utilization, and marketing
//  4. A non-binding Pilot LOI template with an explicit rule that humans run the meetings
//  5. Zero personal e-mail / mailto contact leaks in this public repository.
package cpoloi

import (
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

var (
	calibratedQuestionPattern = regexp.MustCompile(`(?m)^\s*(?:[0-9]+\.|-|\*)\s+.*\?`)
	emailPattern              = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
)

// ValidationResult summarizes parsed sections and fail-closed diagnostics.
type ValidationResult struct {
	HasAccusationAudit      bool
	HasDataTerm             bool
	HasUtilizationTerm      bool
	HasMarketingTerm        bool
	HasLOITemplate          bool
	HasHumanMeetingRule     bool
	CalibratedQuestionCount int
	Errors                  []string
}

// ValidateFile opens and validates a CPO negotiation one-sheet & LOI markdown file.
func ValidateFile(path string) (*ValidationResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open negotiation pack: %w", err)
	}
	defer f.Close()
	return Validate(f)
}

// Validate reads and validates a CPO negotiation one-sheet & LOI markdown stream.
func Validate(r io.Reader) (*ValidationResult, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read negotiation pack: %w", err)
	}
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return nil, errors.New("negotiation pack markdown is empty")
	}

	lower := strings.ToLower(text)
	res := &ValidationResult{}

	if strings.Contains(lower, "accusation audit") && strings.Contains(lower, "you will steal our customers") {
		res.HasAccusationAudit = true
	} else {
		res.Errors = append(res.Errors, `missing accusation audit addressing "you will steal our customers"`)
	}

	res.CalibratedQuestionCount = len(calibratedQuestionPattern.FindAllString(text, -1))
	if !strings.Contains(lower, "calibrated questions") || res.CalibratedQuestionCount < 3 {
		res.Errors = append(res.Errors, fmt.Sprintf("missing calibrated questions section or fewer than 3 open-ended questions (found %d)", res.CalibratedQuestionCount))
	}

	if strings.Contains(lower, "### data") {
		res.HasDataTerm = true
	} else {
		res.Errors = append(res.Errors, "missing non-cash term pillar: data (### Data)")
	}

	if strings.Contains(lower, "### utilization") {
		res.HasUtilizationTerm = true
	} else {
		res.Errors = append(res.Errors, "missing non-cash term pillar: utilization (### Utilization)")
	}

	if strings.Contains(lower, "### marketing") {
		res.HasMarketingTerm = true
	} else {
		res.Errors = append(res.Errors, "missing non-cash term pillar: marketing (### Marketing)")
	}

	if (strings.Contains(lower, "letter of intent") || strings.Contains(lower, "loi template")) &&
		strings.Contains(lower, "non-binding") {
		res.HasLOITemplate = true
	} else {
		res.Errors = append(res.Errors, "missing non-binding Pilot LOI template section")
	}

	if strings.Contains(lower, "human runs the meetings") || strings.Contains(lower, "humans run") {
		res.HasHumanMeetingRule = true
	} else {
		res.Errors = append(res.Errors, "missing explicit governance rule that human runs the meetings")
	}

	if emailPattern.MatchString(text) || strings.Contains(lower, "mailto:") {
		res.Errors = append(res.Errors, "public negotiation pack must not contain personal e-mail addresses")
	}

	return res, nil
}

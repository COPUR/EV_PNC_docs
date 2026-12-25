// Package trizadr validates the PLT-30 TRIZ Architectural Contradiction Register
// CSV and ADR-0025 Markdown document.
package trizadr

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

var (
	requiredColumns = []string{
		"contradiction",
		"prime_benefit",
		"ultimate_goal",
		"chosen_resolution",
		"separation_principle",
	}

	requiredContradictions = []string{
		"Transparent guest price vs margin",
		"Data freshness vs API load",
		"Revocation within 15 min vs decision p95 50 ms",
		"Zero-interaction Plug&Charge vs clear consent",
		"Corridor breadth vs pilot capacity",
		"Hub dependence vs independence",
	}

	validPrinciples = map[string]bool{
		"time":      true,
		"space":     true,
		"condition": true,
		"system":    true,
	}
)

// ContradictionRow represents one validated TRIZ contradiction entry.
type ContradictionRow struct {
	Contradiction       string
	PrimeBenefit        string
	UltimateGoal        string
	ChosenResolution    string
	SeparationPrinciple string
}

// LoadAndValidateCSV loads and strictly validates the TRIZ contradiction CSV.
func LoadAndValidateCSV(path string) ([]ContradictionRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open triz csv: %w", err)
	}
	defer f.Close()
	return ParseAndValidateCSV(f)
}

// ParseAndValidateCSV parses and validates the TRIZ contradiction CSV from r.
func ParseAndValidateCSV(r io.Reader) ([]ContradictionRow, error) {
	cr := csv.NewReader(r)
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read csv header: %w", err)
	}

	colIdx := make(map[string]int, len(header))
	for i, col := range header {
		colIdx[strings.TrimSpace(col)] = i
	}
	for _, req := range requiredColumns {
		if _, ok := colIdx[req]; !ok {
			return nil, fmt.Errorf("missing required column %q", req)
		}
	}

	seen := make(map[string]bool)
	var rows []ContradictionRow
	line := 1
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read csv line %d: %w", line+1, err)
		}
		line++

		get := func(name string) string {
			return strings.TrimSpace(rec[colIdx[name]])
		}

		row := ContradictionRow{
			Contradiction:       get("contradiction"),
			PrimeBenefit:        get("prime_benefit"),
			UltimateGoal:        get("ultimate_goal"),
			ChosenResolution:    get("chosen_resolution"),
			SeparationPrinciple: strings.ToLower(get("separation_principle")),
		}

		if row.Contradiction == "" {
			return nil, fmt.Errorf("line %d: contradiction must not be empty", line)
		}
		if row.PrimeBenefit == "" {
			return nil, fmt.Errorf("line %d: prime_benefit must not be empty", line)
		}
		if row.UltimateGoal == "" {
			return nil, fmt.Errorf("line %d: ultimate_goal must not be empty", line)
		}
		if row.ChosenResolution == "" {
			return nil, fmt.Errorf("line %d: chosen_resolution must not be empty", line)
		}
		if !validPrinciples[row.SeparationPrinciple] {
			return nil, fmt.Errorf("line %d: invalid separation_principle %q", line, row.SeparationPrinciple)
		}
		seen[row.Contradiction] = true
		rows = append(rows, row)
	}

	for _, req := range requiredContradictions {
		if !seen[req] {
			return nil, fmt.Errorf("missing required contradiction %q", req)
		}
	}
	return rows, nil
}

// ValidateADRMarkdown verifies that ADR-0025 documents all 6 named contradictions and traceability IDs.
func ValidateADRMarkdown(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read adr markdown: %w", err)
	}
	content := string(raw)
	required := append([]string{"ADR-0025", "PLT-30", "UC-PLT-31", "PLT-FS-08", "PLT-F39"}, requiredContradictions...)
	for _, tok := range required {
		if !strings.Contains(content, tok) {
			return fmt.Errorf("ADR markdown missing required token %q", tok)
		}
	}
	return nil
}

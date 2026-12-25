// Package cohortplan validates the PLT-31 Pilot Cohort Recruitment and
// Statistical Sample-Size Plan CSV and Markdown specification.
package cohortplan

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const (
	WorkflowIDPattern = "/plt/pilot-cohort-recruitment/corridor-pilot-readiness/mvp-1/cohort-sample-size-plan/v01/publish-recruitment-plan"
)

var requiredColumns = []string{
	"kpi_id",
	"family",
	"confidence_level",
	"margin_of_error_pct",
	"min_trips",
	"peak_window_share_pct",
}

// SampleSizeRow represents one validated KPI sample-size row.
type SampleSizeRow struct {
	KPIID              string
	Family             string
	ConfidenceLevel    string
	MarginOfErrorPct   float64
	MinTrips           int
	PeakWindowSharePct float64
}

// LoadAndValidateCSV loads and strictly validates the cohort sample-size CSV.
func LoadAndValidateCSV(path string) ([]SampleSizeRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open cohort csv: %w", err)
	}
	defer f.Close()
	return ParseAndValidateCSV(f)
}

// ParseAndValidateCSV parses and validates the cohort sample-size CSV from r.
func ParseAndValidateCSV(r io.Reader) ([]SampleSizeRow, error) {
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

	var rows []SampleSizeRow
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

		margin, err := strconv.ParseFloat(get("margin_of_error_pct"), 64)
		if err != nil || margin <= 0 || margin > 10.0 {
			return nil, fmt.Errorf("line %d: margin_of_error_pct must be in (0, 10], got %q", line, get("margin_of_error_pct"))
		}
		trips, err := strconv.Atoi(get("min_trips"))
		if err != nil || trips <= 0 {
			return nil, fmt.Errorf("line %d: min_trips must be positive, got %q", line, get("min_trips"))
		}
		peak, err := strconv.ParseFloat(get("peak_window_share_pct"), 64)
		if err != nil || peak <= 0 || peak > 100.0 {
			return nil, fmt.Errorf("line %d: peak_window_share_pct must be in (0, 100], got %q", line, get("peak_window_share_pct"))
		}

		rows = append(rows, SampleSizeRow{
			KPIID:              get("kpi_id"),
			Family:             get("family"),
			ConfidenceLevel:    get("confidence_level"),
			MarginOfErrorPct:   margin,
			MinTrips:           trips,
			PeakWindowSharePct: peak,
		})
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("cohort sample-size CSV must contain at least one row")
	}
	return rows, nil
}

// ValidateSpecMarkdown verifies all required PLT-31 channels, consent route, peak-window sampling, and traceability.
func ValidateSpecMarkdown(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read spec markdown: %w", err)
	}
	content := string(raw)
	required := []string{
		"PLT-31",
		"UC-PLT-32",
		"PLT-FS-09",
		"PLT-F40",
		WorkflowIDPattern,
		"EV owner communities",
		"Rental fleets",
		"Togg owner groups",
		"ZES users",
		"Trugo users",
		"KVKK",
		"Peak-Window Sampling",
	}
	for _, tok := range required {
		if !strings.Contains(content, tok) {
			return fmt.Errorf("spec markdown missing required token %q", tok)
		}
	}
	return nil
}

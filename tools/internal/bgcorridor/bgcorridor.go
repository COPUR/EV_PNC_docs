// Package bgcorridor validates the PLT-48 Bulgaria (BG) Corridor Roaming
// Coverage Assessment CSV and Markdown specification.
package bgcorridor

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const (
	WorkflowIDPattern = "/plt/corridor-cpo-coverage/corridor-pilot-readiness/mvp-1/bulgaria-corridor-coverage/v01/assess-bg-corridor"
)

var (
	requiredColumns = []string{"hub_name", "bg_covered", "protocol", "corridor_routes", "notes"}
	requiredHubs    = []string{"GIREVE", "Hubject", "e-clearing.net"}
)

// HubRow represents one validated roaming hub assessment row for Bulgaria.
type HubRow struct {
	HubName        string
	BGCovered      bool
	Protocol       string
	CorridorRoutes string
	Notes          string
}

// LoadAndValidateCSV loads and strictly validates the BG corridor CSV register.
func LoadAndValidateCSV(path string) ([]HubRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open bg corridor csv: %w", err)
	}
	defer f.Close()
	return ParseAndValidateCSV(f)
}

// ParseAndValidateCSV parses and validates the BG corridor CSV from r.
func ParseAndValidateCSV(r io.Reader) ([]HubRow, error) {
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
	var rows []HubRow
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

		hub := get("hub_name")
		covered, err := strconv.ParseBool(get("bg_covered"))
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid boolean for bg_covered: %w", line, err)
		}
		if hub == "GIREVE" && covered {
			return nil, fmt.Errorf("line %d: GIREVE must have bg_covered=false", line)
		}

		seen[hub] = true
		rows = append(rows, HubRow{
			HubName:        hub,
			BGCovered:      covered,
			Protocol:       get("protocol"),
			CorridorRoutes: get("corridor_routes"),
			Notes:          get("notes"),
		})
	}

	for _, req := range requiredHubs {
		if !seen[req] {
			return nil, fmt.Errorf("missing required hub %q", req)
		}
	}
	return rows, nil
}

// ValidateSpecMarkdown verifies required PLT-48 hubs, BG corridor assessment, and traceability.
func ValidateSpecMarkdown(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read spec markdown: %w", err)
	}
	content := string(raw)
	required := []string{
		"PLT-48",
		"UC-PLT-22",
		"PLT-FS-09",
		"PLT-F81",
		WorkflowIDPattern,
		"GIREVE",
		"Hubject",
		"e-clearing.net",
		"Bulgaria",
	}
	for _, tok := range required {
		if !strings.Contains(content, tok) {
			return fmt.Errorf("spec markdown missing required token %q", tok)
		}
	}
	return nil
}

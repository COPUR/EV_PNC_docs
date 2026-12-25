// Package bilateralocpi validates the PLT-26 Non-Hub Bilateral OCPI Plan
// CSV register and Markdown specification.
package bilateralocpi

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const (
	WorkflowIDPattern = "/plt/non-hub-bilateral-ocpi/corridor-pilot-readiness/mvp-1/bilateral-ocpi-plan/v01/publish-bilateral-plan"
)

var (
	requiredColumns = []string{
		"cpo_name",
		"hubject_connected",
		"gireve_connected",
		"tr_platform",
		"epdk_roaming_status",
		"bilateral_ocpi_version",
		"onboarding_wave",
		"bilateral_plan",
	}

	requiredCPOs = []string{"Trugo", "Esarj"}
)

// CPORow represents one validated Turkish CPO row in the bilateral OCPI register.
type CPORow struct {
	CPOName              string
	HubjectConnected     bool
	GIREVEConnected      bool
	TRPlatform           string
	EPDKRoamingStatus    string
	BilateralOCPIVersion string
	OnboardingWave       string
	BilateralPlan        string
}

// LoadAndValidateCSV loads and strictly validates a bilateral OCPI CSV register.
func LoadAndValidateCSV(path string) ([]CPORow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open bilateral csv: %w", err)
	}
	defer f.Close()
	return ParseAndValidateCSV(f)
}

// ParseAndValidateCSV parses and validates the bilateral OCPI CSV from r.
func ParseAndValidateCSV(r io.Reader) ([]CPORow, error) {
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
	var rows []CPORow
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

		name := get("cpo_name")
		if name == "" {
			return nil, fmt.Errorf("line %d: cpo_name must not be empty", line)
		}
		if seen[name] {
			return nil, fmt.Errorf("line %d: duplicate cpo_name %q", line, name)
		}
		seen[name] = true

		hubject, err := strconv.ParseBool(get("hubject_connected"))
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid boolean for hubject_connected: %w", line, err)
		}
		gireve, err := strconv.ParseBool(get("gireve_connected"))
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid boolean for gireve_connected: %w", line, err)
		}

		row := CPORow{
			CPOName:              name,
			HubjectConnected:     hubject,
			GIREVEConnected:      gireve,
			TRPlatform:           get("tr_platform"),
			EPDKRoamingStatus:    get("epdk_roaming_status"),
			BilateralOCPIVersion: get("bilateral_ocpi_version"),
			OnboardingWave:       get("onboarding_wave"),
			BilateralPlan:        get("bilateral_plan"),
		}

		if row.EPDKRoamingStatus == "" {
			return nil, fmt.Errorf("line %d: epdk_roaming_status must not be empty for %s", line, name)
		}
		if !row.HubjectConnected && !row.GIREVEConnected {
			if row.BilateralOCPIVersion == "" {
				return nil, fmt.Errorf("line %d: bilateral_ocpi_version must not be empty for non-hub CPO %s", line, name)
			}
			if row.OnboardingWave == "" {
				return nil, fmt.Errorf("line %d: onboarding_wave must not be empty for non-hub CPO %s", line, name)
			}
			if row.BilateralPlan == "" {
				return nil, fmt.Errorf("line %d: bilateral_plan must not be empty for non-hub CPO %s", line, name)
			}
		}

		rows = append(rows, row)
	}

	for _, req := range requiredCPOs {
		if !seen[req] {
			return nil, fmt.Errorf("missing required CPO %q", req)
		}
	}
	return rows, nil
}

// ValidateSpecMarkdown verifies required PLT-26 platforms, CPOs, EPDK rules, and traceability.
func ValidateSpecMarkdown(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read spec markdown: %w", err)
	}
	content := string(raw)
	requiredTokens := []string{
		"PLT-26",
		"UC-PLT-29",
		"PLT-FS-09",
		"PLT-F35",
		WorkflowIDPattern,
		"Ortak Dolaşım Platformu",
		"Ortak Şarj Platformu",
		"EVCify",
		"Trugo",
		"Esarj",
		"Hubject",
		"GIREVE",
		"EPDK",
		"OCPI 2.2.1",
	}
	for _, tok := range requiredTokens {
		if !strings.Contains(content, tok) {
			return fmt.Errorf("spec markdown missing required token %q", tok)
		}
	}
	return nil
}

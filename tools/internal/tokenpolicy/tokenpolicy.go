// Package tokenpolicy validates the PLT-19 Charging Token Type and Policy
// Enforcement Matrix CSV and Markdown specification.
package tokenpolicy

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	WorkflowIDPattern = "/plt/token-policy-matrix/program-docs-governance/mvp-1/token-auth-policy-spec/v01/publish-token-matrix"
)

var (
	requiredColumns = []string{
		"token_type",
		"whitelist",
		"authorizer",
		"policy_check_point",
		"offline_behaviour",
		"driver_message_code",
		"driver_message",
	}

	requiredTokenTypes = []string{"RFID", "APP_USER", "AD_HOC_USER", "EMAID"}

	knownTokenTypes = map[string]bool{
		"RFID":        true,
		"APP_USER":    true,
		"AD_HOC_USER": true,
		"EMAID":       true,
	}

	validWhitelists = map[string]bool{
		"ALWAYS":          true,
		"ALLOWED":         true,
		"ALLOWED_OFFLINE": true,
		"NEVER":           true,
	}
)

// MatrixRow represents one validated row of the token policy enforcement matrix.
type MatrixRow struct {
	TokenType         string
	Whitelist         string
	Authorizer        string
	PolicyCheckPoint  string
	OfflineBehaviour  string
	DriverMessageCode string
	DriverMessage     string
}

// LoadAndValidateCSV reads and strictly validates a token policy matrix CSV file.
func LoadAndValidateCSV(path string) ([]MatrixRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open matrix csv: %w", err)
	}
	defer f.Close()
	return ParseAndValidateCSV(f)
}

// ParseAndValidateCSV parses and strictly validates a token policy matrix from r.
func ParseAndValidateCSV(r io.Reader) ([]MatrixRow, error) {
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

	seen := make(map[string]bool, len(requiredTokenTypes))
	var rows []MatrixRow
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

		row := MatrixRow{
			TokenType:         get("token_type"),
			Whitelist:         get("whitelist"),
			Authorizer:        get("authorizer"),
			PolicyCheckPoint:  get("policy_check_point"),
			OfflineBehaviour:  get("offline_behaviour"),
			DriverMessageCode: get("driver_message_code"),
			DriverMessage:     get("driver_message"),
		}

		if !knownTokenTypes[row.TokenType] {
			return nil, fmt.Errorf("line %d: unknown token_type %q", line, row.TokenType)
		}
		if seen[row.TokenType] {
			return nil, fmt.Errorf("line %d: duplicate token_type %q", line, row.TokenType)
		}
		seen[row.TokenType] = true

		if !validWhitelists[row.Whitelist] {
			return nil, fmt.Errorf("line %d: invalid whitelist %q for %s", line, row.Whitelist, row.TokenType)
		}
		if row.Authorizer == "" {
			return nil, fmt.Errorf("line %d: authorizer must not be empty for %s", line, row.TokenType)
		}
		if row.PolicyCheckPoint == "" {
			return nil, fmt.Errorf("line %d: policy_check_point must not be empty for %s", line, row.TokenType)
		}
		if row.OfflineBehaviour == "" {
			return nil, fmt.Errorf("line %d: offline_behaviour must not be empty for %s", line, row.TokenType)
		}
		if row.DriverMessageCode == "" {
			return nil, fmt.Errorf("line %d: driver_message_code must not be empty for %s", line, row.TokenType)
		}
		if row.DriverMessage == "" {
			return nil, fmt.Errorf("line %d: driver_message must not be empty for %s", line, row.TokenType)
		}

		rows = append(rows, row)
	}

	for _, req := range requiredTokenTypes {
		if !seen[req] {
			return nil, fmt.Errorf("missing required token type %q", req)
		}
	}
	return rows, nil
}

// ValidateSpecMarkdown verifies that the PLT-19 markdown specification contains
// all required token types, traceability IDs, workflow pattern, and policy sections.
func ValidateSpecMarkdown(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read spec markdown: %w", err)
	}
	content := string(raw)
	requiredTokens := []string{
		"PLT-19",
		"UC-PLT-26",
		"PLT-FS-08",
		"PLT-F29",
		WorkflowIDPattern,
		"RFID",
		"APP_USER",
		"AD_HOC_USER",
		"EMAID",
		"Offline Behaviour",
		"Driver-Facing Messages",
		"POLICY_BLOCK_RFID",
		"POLICY_BLOCK_APP_USER",
		"POLICY_BLOCK_AD_HOC",
		"POLICY_BLOCK_EMAID",
	}
	for _, tok := range requiredTokens {
		if !strings.Contains(content, tok) {
			return fmt.Errorf("spec markdown missing required token %q", tok)
		}
	}
	return nil
}

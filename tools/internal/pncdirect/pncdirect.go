// Package pncdirect validates the PLT-49 Hubject Plug&Charge Direct quarterly tracking note.
package pncdirect

import (
	"fmt"
	"os"
	"strings"
)

const (
	WorkflowIDPattern = "/plt/pnc-pki-readiness/program-docs-governance/mvp-1/hubject-pnc-direct-note/v01/publish-quarterly-note"
)

// ValidateNote verifies all required PLT-49 quarterly note sections and traceability fields.
func ValidateNote(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read quarterly note: %w", err)
	}
	content := string(raw)
	required := []string{
		"PLT-49",
		"UC-PLT-21",
		"PLT-FS-08",
		"PLT-F82",
		WorkflowIDPattern,
		"Review Quarter:",
		"Next Review Date:",
		"Hubject Plug&Charge Direct",
		"Guest + Plug&Charge Promise",
	}
	for _, tok := range required {
		if !strings.Contains(content, tok) {
			return fmt.Errorf("quarterly note missing required token %q", tok)
		}
	}
	return nil
}

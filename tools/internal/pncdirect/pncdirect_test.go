package pncdirect_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/COPUR/EV_PNC_docs/tools/internal/pncdirect"
)

func TestValidateLiveQuarterlyNote(t *testing.T) {
	notePath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-49-hubject-pnc-direct-quarterly-note.md")
	if err := pncdirect.ValidateNote(notePath); err != nil {
		t.Fatalf("live PLT-49 quarterly note failed validation: %v", err)
	}
}

func TestValidateNoteRejectsIncomplete(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bad.md")
	if err := os.WriteFile(p, []byte("# PLT-49\nIncomplete\n"), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	err := pncdirect.ValidateNote(p)
	if err == nil {
		t.Fatal("expected error for incomplete note, got nil")
	}
	if !strings.Contains(err.Error(), "missing required token") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateNoteMissingFile(t *testing.T) {
	if err := pncdirect.ValidateNote("/nonexistent/plt-49.md"); err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

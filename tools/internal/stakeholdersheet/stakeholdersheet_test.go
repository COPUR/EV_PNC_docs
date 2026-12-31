package stakeholdersheet_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/COPUR/EV_PNC_docs/tools/internal/stakeholdersheet"
)

func TestValidateLiveStakeholderSheet(t *testing.T) {
	specPath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-29-epdk-edevlet-stakeholder-sheet.md")
	res, err := stakeholdersheet.ValidateMarkdown(specPath)
	if err != nil {
		t.Fatalf("live PLT-29 stakeholder sheet failed validation: %v", err)
	}
	if res.CalibratedQuestions < 4 {
		t.Fatalf("expected at least 4 calibrated questions, got %d", res.CalibratedQuestions)
	}
}

func TestValidateMarkdownRejectsIncompleteSheets(t *testing.T) {
	cases := []struct {
		name    string
		content string
		wantErr string
	}{
		{
			name:    "missing_accusation_audit",
			content: "# PLT-29\nUC-PLT-20 PLT-FS-08 PLT-F38 EPDK e-Devlet\n",
			wantErr: "missing required token",
		},
		{
			name: "too_few_calibrated_questions",
			content: strings.Join([]string{
				"PLT-29 UC-PLT-20 PLT-FS-08 PLT-F38",
				"EPDK e-Devlet",
				"Accusation Audit",
				"private company asks the state to host infrastructure",
				"data quality",
				"liability",
				"build cost",
				"open-source reference implementation",
				"no state build cost",
				"Calibrated Questions",
				"- How would EPDK prefer to validate incoming CPO feeds?",
			}, "\n"),
			wantErr: "at least 4 calibrated questions",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), tc.name+".md")
			if err := os.WriteFile(p, []byte(tc.content), 0o600); err != nil {
				t.Fatalf("write fixture: %v", err)
			}
			_, err := stakeholdersheet.ValidateMarkdown(p)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestValidateMarkdownMissingFile(t *testing.T) {
	if _, err := stakeholdersheet.ValidateMarkdown("/nonexistent/plt-29.md"); err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

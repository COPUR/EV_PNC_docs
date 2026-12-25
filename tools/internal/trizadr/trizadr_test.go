package trizadr_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/COPUR/EV_PNC_docs/tools/internal/trizadr"
)

func TestValidateLiveTRIZRegisterAndADR(t *testing.T) {
	csvPath := filepath.Join("..", "..", "..", "docs", "adr", "0025-triz-contradiction-register.csv")
	adrPath := filepath.Join("..", "..", "..", "docs", "adr", "0025-triz-architectural-contradiction-register.md")

	rows, err := trizadr.LoadAndValidateCSV(csvPath)
	if err != nil {
		t.Fatalf("live TRIZ CSV failed validation: %v", err)
	}
	if len(rows) != 6 {
		t.Fatalf("expected 6 TRIZ contradictions, got %d", len(rows))
	}
	if err := trizadr.ValidateADRMarkdown(adrPath); err != nil {
		t.Fatalf("live ADR-0025 markdown failed validation: %v", err)
	}
}

func TestRejectsInvalidCSVFailClosed(t *testing.T) {
	cases := []struct {
		name    string
		content string
		wantErr string
	}{
		{
			name:    "missing_header",
			content: "bad,header\n",
			wantErr: "missing required column",
		},
		{
			name: "invalid_separation_principle",
			content: "contradiction,prime_benefit,ultimate_goal,chosen_resolution,separation_principle\n" +
				"Transparent guest price vs margin,Trust,Sustainable margin,Bundled fee,magic\n",
			wantErr: "invalid separation_principle",
		},
		{
			name: "missing_required_contradiction",
			content: "contradiction,prime_benefit,ultimate_goal,chosen_resolution,separation_principle\n" +
				"Transparent guest price vs margin,Trust,Sustainable margin,Bundled fee,condition\n",
			wantErr: "missing required contradiction",
		},
		{
			name: "empty_resolution",
			content: "contradiction,prime_benefit,ultimate_goal,chosen_resolution,separation_principle\n" +
				"Transparent guest price vs margin,Trust,Sustainable margin,,condition\n",
			wantErr: "chosen_resolution must not be empty",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), tc.name+".csv")
			if err := os.WriteFile(p, []byte(tc.content), 0o600); err != nil {
				t.Fatalf("write fixture: %v", err)
			}
			_, err := trizadr.LoadAndValidateCSV(p)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestValidateADRMarkdownRejectsIncomplete(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bad.md")
	if err := os.WriteFile(p, []byte("# ADR-0025\nIncomplete\n"), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	if err := trizadr.ValidateADRMarkdown(p); err == nil {
		t.Fatal("expected error for incomplete ADR markdown, got nil")
	}
}

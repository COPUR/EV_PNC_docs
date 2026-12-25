package bgcorridor_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/COPUR/EV_PNC_docs/tools/internal/bgcorridor"
)

func TestValidateLiveBGCorridorCSVAndSpec(t *testing.T) {
	csvPath := filepath.Join("..", "..", "..", "docs", "pilot", "plt-48-bulgaria-corridor-coverage.csv")
	specPath := filepath.Join("..", "..", "..", "docs", "pilot", "plt-48-bulgaria-corridor-coverage.md")

	rows, err := bgcorridor.LoadAndValidateCSV(csvPath)
	if err != nil {
		t.Fatalf("live BG corridor CSV failed validation: %v", err)
	}
	if len(rows) < 3 {
		t.Fatalf("expected at least 3 hub rows (GIREVE, Hubject, e-clearing.net), got %d", len(rows))
	}
	if err := bgcorridor.ValidateSpecMarkdown(specPath); err != nil {
		t.Fatalf("live PLT-48 spec markdown failed validation: %v", err)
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
			name: "missing_required_hub",
			content: "hub_name,bg_covered,protocol,corridor_routes,notes\n" +
				"GIREVE,false,eMIP/OCPI,None,Confirmed no BG coverage\n",
			wantErr: "missing required hub",
		},
		{
			name: "invalid_bool",
			content: "hub_name,bg_covered,protocol,corridor_routes,notes\n" +
				"GIREVE,maybe,eMIP/OCPI,None,Confirmed\n",
			wantErr: "invalid boolean",
		},
		{
			name: "gireve_wrongly_true",
			content: "hub_name,bg_covered,protocol,corridor_routes,notes\n" +
				"GIREVE,true,eMIP/OCPI,Sofia,Wrong\n" +
				"Hubject,true,OICP 2.3,Kapitan Andreevo-Sofia-Kalotina,OK\n" +
				"e-clearing.net,true,OCHP/OCPI,Sofia-Plovdiv,OK\n",
			wantErr: "GIREVE must have bg_covered=false",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), tc.name+".csv")
			if err := os.WriteFile(p, []byte(tc.content), 0o600); err != nil {
				t.Fatalf("write fixture: %v", err)
			}
			_, err := bgcorridor.LoadAndValidateCSV(p)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestValidateSpecMarkdownRejectsIncomplete(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bad.md")
	if err := os.WriteFile(p, []byte("# PLT-48\nIncomplete\n"), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	if err := bgcorridor.ValidateSpecMarkdown(p); err == nil {
		t.Fatal("expected error for incomplete spec markdown, got nil")
	}
}

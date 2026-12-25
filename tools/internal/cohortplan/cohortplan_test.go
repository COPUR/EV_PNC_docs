package cohortplan_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/COPUR/EV_PNC_docs/tools/internal/cohortplan"
)

func TestValidateLiveCohortPlanCSVAndSpec(t *testing.T) {
	csvPath := filepath.Join("..", "..", "..", "docs", "pilot", "plt-31-cohort-sample-size.csv")
	specPath := filepath.Join("..", "..", "..", "docs", "pilot", "plt-31-pilot-cohort-recruitment-plan.md")

	rows, err := cohortplan.LoadAndValidateCSV(csvPath)
	if err != nil {
		t.Fatalf("live cohort sample-size CSV failed validation: %v", err)
	}
	if len(rows) < 5 {
		t.Fatalf("expected at least 5 KPI sample-size rows, got %d", len(rows))
	}
	if err := cohortplan.ValidateSpecMarkdown(specPath); err != nil {
		t.Fatalf("live PLT-31 spec markdown failed validation: %v", err)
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
			name: "zero_min_trips",
			content: "kpi_id,family,confidence_level,margin_of_error_pct,min_trips,peak_window_share_pct\n" +
				"KPI-1,NAV,95%,5.0,0,30\n",
			wantErr: "min_trips must be positive",
		},
		{
			name: "invalid_margin",
			content: "kpi_id,family,confidence_level,margin_of_error_pct,min_trips,peak_window_share_pct\n" +
				"KPI-1,NAV,95%,15.0,385,30\n",
			wantErr: "margin_of_error_pct",
		},
		{
			name: "invalid_peak_share",
			content: "kpi_id,family,confidence_level,margin_of_error_pct,min_trips,peak_window_share_pct\n" +
				"KPI-1,NAV,95%,5.0,385,0\n",
			wantErr: "peak_window_share_pct",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), tc.name+".csv")
			if err := os.WriteFile(p, []byte(tc.content), 0o600); err != nil {
				t.Fatalf("write fixture: %v", err)
			}
			_, err := cohortplan.LoadAndValidateCSV(p)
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
	if err := os.WriteFile(p, []byte("# PLT-31\nIncomplete\n"), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	if err := cohortplan.ValidateSpecMarkdown(p); err == nil {
		t.Fatal("expected error for incomplete spec markdown, got nil")
	}
}

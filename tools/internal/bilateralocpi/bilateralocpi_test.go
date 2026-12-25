package bilateralocpi_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/COPUR/EV_PNC_docs/tools/internal/bilateralocpi"
)

func TestValidateLiveBilateralPlanCSVAndSpec(t *testing.T) {
	csvPath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-26-non-hub-bilateral-ocpi.csv")
	specPath := filepath.Join("..", "..", "..", "docs", "compliance", "plt-26-non-hub-bilateral-ocpi-plan.md")

	rows, err := bilateralocpi.LoadAndValidateCSV(csvPath)
	if err != nil {
		t.Fatalf("live bilateral OCPI CSV failed validation: %v", err)
	}
	if len(rows) < 4 {
		t.Fatalf("expected at least 4 Turkish CPO rows, got %d", len(rows))
	}

	seen := map[string]bool{}
	nonHubCount := 0
	for _, r := range rows {
		seen[r.CPOName] = true
		if !r.HubjectConnected && !r.GIREVEConnected {
			nonHubCount++
			if r.BilateralOCPIVersion == "" || r.OnboardingWave == "" || r.BilateralPlan == "" {
				t.Errorf("non-hub CPO %s missing bilateral OCPI coverage plan fields", r.CPOName)
			}
		}
	}
	for _, req := range []string{"Trugo", "Esarj"} {
		if !seen[req] {
			t.Errorf("missing required Turkish CPO %q", req)
		}
	}
	if nonHubCount == 0 {
		t.Fatal("expected at least one non-hub CPO with a bilateral OCPI plan")
	}

	if err := bilateralocpi.ValidateSpecMarkdown(specPath); err != nil {
		t.Fatalf("live spec markdown failed validation: %v", err)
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
			name: "missing_required_cpo",
			content: "cpo_name,hubject_connected,gireve_connected,tr_platform,epdk_roaming_status,bilateral_ocpi_version,onboarding_wave,bilateral_plan\n" +
				"ZES,false,false,Ortak Dolaşım Platformu,compliant,2.2.1,Wave-1,Direct OCPI 2.2.1 credentials exchange\n",
			wantErr: "missing required CPO",
		},
		{
			name: "non_hub_missing_plan",
			content: "cpo_name,hubject_connected,gireve_connected,tr_platform,epdk_roaming_status,bilateral_ocpi_version,onboarding_wave,bilateral_plan\n" +
				"Trugo,false,false,Ortak Dolaşım Platformu,compliant,2.2.1,Wave-1,\n" +
				"Esarj,true,false,Ortak Şarj Platformu,compliant,2.2.1,Hub-First,Hubject primary\n",
			wantErr: "bilateral_plan must not be empty",
		},
		{
			name: "invalid_bool",
			content: "cpo_name,hubject_connected,gireve_connected,tr_platform,epdk_roaming_status,bilateral_ocpi_version,onboarding_wave,bilateral_plan\n" +
				"Trugo,maybe,false,Ortak Dolaşım Platformu,compliant,2.2.1,Wave-1,Direct OCPI\n",
			wantErr: "invalid boolean",
		},
		{
			name: "duplicate_cpo",
			content: "cpo_name,hubject_connected,gireve_connected,tr_platform,epdk_roaming_status,bilateral_ocpi_version,onboarding_wave,bilateral_plan\n" +
				"Trugo,false,false,Ortak Dolaşım Platformu,compliant,2.2.1,Wave-1,Direct OCPI\n" +
				"Trugo,false,false,Ortak Dolaşım Platformu,compliant,2.2.1,Wave-1,Direct OCPI\n",
			wantErr: "duplicate cpo_name",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), tc.name+".csv")
			if err := os.WriteFile(p, []byte(tc.content), 0o600); err != nil {
				t.Fatalf("write fixture: %v", err)
			}
			_, err := bilateralocpi.LoadAndValidateCSV(p)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestValidateSpecMarkdownRejectsMissingTokens(t *testing.T) {
	p := filepath.Join(t.TempDir(), "incomplete.md")
	if err := os.WriteFile(p, []byte("# Incomplete\n"), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	if err := bilateralocpi.ValidateSpecMarkdown(p); err == nil {
		t.Fatal("expected error for incomplete spec markdown, got nil")
	}
}

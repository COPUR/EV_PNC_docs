package contracts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRealNavigatorStage6bOpenAPIContract(t *testing.T) {
	path := filepath.Join("..", "..", "..", "docs", "contracts", "openapi", "navigator-stage6b-rpc-v1.yaml")
	res, err := ValidateNavigatorStage6bFile(path)
	if err != nil {
		t.Fatalf("ValidateNavigatorStage6bFile(%s): %v", path, err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("expected 0 Stage 6b contract errors, got %v", res.Errors)
	}
	if res.OperationCount < 7 {
		t.Fatalf("expected at least 7 navigator/RPC operations, got %d", res.OperationCount)
	}
	if res.Endpoints["corridor-telemetry"] != "ev-telemetry-agent-tq" {
		t.Fatalf("unexpected corridor-telemetry queue: %q", res.Endpoints["corridor-telemetry"])
	}
	if res.Endpoints["commercial-concierge"] != "ev-commercial-concierge-tq" {
		t.Fatalf("unexpected commercial-concierge queue: %q", res.Endpoints["commercial-concierge"])
	}
}

func TestRealNavigatorGherkinSuite(t *testing.T) {
	path := filepath.Join("..", "..", "..", "docs", "pilot", "acceptance", "ev-navigator-polyglot-orchestration.feature")
	res, err := ValidateGherkinFeatureFile(path, 16)
	if err != nil {
		t.Fatalf("ValidateGherkinFeatureFile(%s): %v", path, err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("expected 0 Gherkin suite errors, got %v", res.Errors)
	}
	if res.RuleCount < 5 {
		t.Fatalf("expected at least 5 BDD Rule blocks, got %d", res.RuleCount)
	}
	if len(res.UseCaseTags) < 16 {
		t.Fatalf("expected at least 16 distinct @UC-NAV-* tags, got %d (%v)", len(res.UseCaseTags), res.UseCaseTags)
	}
}

func TestRealNavigatorPRDAndADR0024PresentAndDissolved(t *testing.T) {
	prdPath := filepath.Join("..", "..", "..", "docs", "prd", "ev-navigator-route-planner-prd.md")
	prdBytes, err := os.ReadFile(prdPath)
	if err != nil {
		t.Fatalf("read PRD %s: %v", prdPath, err)
	}
	prd := string(prdBytes)
	requiredPRDTokens := []string{
		"EVNavigatorTripWorkflow",
		"EV_PNC_planner",
		"CommercialConciergeService",
		"CorridorTelemetryService",
		"ADR-0021",
		"ADR-0024",
		"KPI-1",
		"KPI-7",
		"UC-NAV-01",
		"UC-NAV-16",
	}
	for _, tok := range requiredPRDTokens {
		if !strings.Contains(prd, tok) {
			t.Errorf("PRD missing required architectural token %q", tok)
		}
	}
	if strings.Contains(prd, "Open Decisions Requiring Sign-Off") {
		t.Errorf("PRD must have all PO decisions dissolved homogeneously (found unresolved open-decisions heading)")
	}

	adrPath := filepath.Join("..", "..", "..", "docs", "adr", "0024-ev-navigator-polyglot-durable-agent-orchestration.md")
	adrBytes, err := os.ReadFile(adrPath)
	if err != nil {
		t.Fatalf("read ADR-0024 %s: %v", adrPath, err)
	}
	adr := string(adrBytes)
	for _, tok := range []string{"# ADR-0024:", "EV_PNC_planner", "Java 26", "Go 1.27", "Zero-Python"} {
		if !strings.Contains(adr, tok) {
			t.Errorf("ADR-0024 missing required token %q", tok)
		}
	}
}

func TestNavigatorStage6bRejectsPythonAndPIIAndFloatMoney(t *testing.T) {
	badSpec := `
openapi: "3.0.3"
jsonSchemaDialect: "https://json-schema.org/draft-07/schema"
x-evpnc-polyglot-routing:
  orchestratorRepo: "EV_PNC_other"
  orchestratorRuntime: "Python 3.12"
  zeroPythonCompliant: false
  endpoints:
    corridor-telemetry:
      targetQueue: "wrong-tq"
    commercial-concierge:
      targetQueue: "ev-commercial-concierge-tq"
      handlerRuntime: "Python 3.12"
paths:
  /v1/navigator/trips:
    post:
      responses:
        "200":
          description: ok
components:
  schemas:
    BadQuote:
      type: object
      properties:
        maxPriceMinorPerKwh:
          type: number
        vin:
          type: string
`
	res, err := ValidateNavigatorStage6bReader(strings.NewReader(badSpec))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	assertHasError(t, res.Errors, "3.1.0")
	assertHasError(t, res.Errors, "EV_PNC_planner")
	assertHasError(t, res.Errors, "zeroPythonCompliant")
	assertHasError(t, res.Errors, "Java 26")
	assertHasError(t, res.Errors, "Idempotency-Key")
	assertHasError(t, res.Errors, "forbidden PII field")
	assertHasError(t, res.Errors, "integer")
}

func TestGherkinValidatorRejectsMultipleWhenAndMissingTags(t *testing.T) {
	badFeature := `
Feature: Broken suite

  Scenario: Missing UC tag and two When steps
    Given a driver
    When the driver plans a route
    When the driver approves a detour
    Then a plan is shown
`
	res, err := ValidateGherkinFeatureReader(strings.NewReader(badFeature), 2)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	assertHasError(t, res.Errors, "@UC-NAV-*")
	assertHasError(t, res.Errors, "multiple When steps")
	assertHasError(t, res.Errors, "@resilience")
	assertHasError(t, res.Errors, "@compensation")
}

package navigator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func assertContainsError(t *testing.T, errs []string, substr string) {
	t.Helper()
	for _, e := range errs {
		if strings.Contains(e, substr) {
			return
		}
	}
	t.Errorf("expected error containing %q, got %v", substr, errs)
}

func TestRealNavigatorStage6bOpenAPIContract(t *testing.T) {
	path := filepath.Join("..", "..", "..", "docs", "contracts", "openapi", "navigator-stage6b-rpc-v1.yaml")
	res, err := ValidateStage6bFile(path)
	if err != nil {
		t.Fatalf("ValidateStage6bFile(%s): %v", path, err)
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
	for _, tok := range []string{
		"EVNavigatorTripWorkflow", "EV_PNC_planner", "CommercialConciergeService",
		"CorridorTelemetryService", "ADR-0021", "ADR-0024", "KPI-1", "KPI-7", "UC-NAV-01", "UC-NAV-16",
	} {
		if !strings.Contains(prd, tok) {
			t.Errorf("PRD missing required architectural token %q", tok)
		}
	}
	if strings.Contains(prd, "Open Decisions Requiring Sign-Off") {
		t.Errorf("PRD must have all PO decisions dissolved homogeneously")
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

func TestStage6bRejectsPythonAndPIIAndFloatMoney(t *testing.T) {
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
      parameters:
        - name: Accept-Language
          in: header
          required: false
          schema:
            type: string
            enum: ["tr", "en"]
      responses:
        "200":
          description: ok
        "400":
          description: bad
          content:
            application/json:
              schema:
                type: object
components:
  schemas:
    CurrencyCode:
      type: string
      enum: ["TRY", "USD"]
    BadQuote:
      type: object
      properties:
        maxPriceMinorPerKwh:
          type: number
        marginBps:
          type: integer
          maximum: 2500
        vin:
          type: string
`
	res, err := ValidateStage6bReader(strings.NewReader(badSpec))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	assertContainsError(t, res.Errors, "3.1.0")
	assertContainsError(t, res.Errors, "EV_PNC_planner")
	assertContainsError(t, res.Errors, "zeroPythonCompliant")
	assertContainsError(t, res.Errors, "Java 26")
	assertContainsError(t, res.Errors, "Idempotency-Key")
	assertContainsError(t, res.Errors, "application/problem+json")
	assertContainsError(t, res.Errors, "forbidden PII field")
	assertContainsError(t, res.Errors, "integer")
	assertContainsError(t, res.Errors, "marginBps")
	assertContainsError(t, res.Errors, "unsupported currency")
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
	assertContainsError(t, res.Errors, "@UC-NAV-*")
	assertContainsError(t, res.Errors, "multiple When steps")
	assertContainsError(t, res.Errors, "@resilience")
	assertContainsError(t, res.Errors, "@compensation")
}

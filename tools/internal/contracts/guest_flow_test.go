package contracts

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRealGuestFlowOpenAPIContract(t *testing.T) {
	path := filepath.Join("..", "..", "..", "docs", "contracts", "openapi", "guest-flow-v1.yaml")
	res, err := ValidateGuestFlowOpenAPIFile(path)
	if err != nil {
		t.Fatalf("ValidateGuestFlowOpenAPIFile(%s): %v", path, err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("expected 0 contract errors, got %v", res.Errors)
	}
	if res.OperationCount < 4 {
		t.Fatalf("expected at least 4 /v1/guest/* operations, got %d", res.OperationCount)
	}
}

func TestRejectsInvalidOpenAPIVersionAndDialect(t *testing.T) {
	yaml := `
openapi: "3.0.3"
jsonSchemaDialect: "https://json-schema.org/draft-07/schema"
paths:
  /guest/quotes:
    post:
      responses:
        "200":
          description: ok
`
	res, err := ValidateGuestFlowOpenAPIReader(strings.NewReader(yaml))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	assertHasError(t, res.Errors, "3.1.0")
	assertHasError(t, res.Errors, "draft/2020-12")
	assertHasError(t, res.Errors, "/v1/guest/")
}

func TestRejectsPIIAndFloatMoneyAndMissingHeaders(t *testing.T) {
	yaml := `
openapi: "3.1.0"
jsonSchemaDialect: "https://json-schema.org/draft/2020-12/schema"
paths:
  /v1/guest/quotes:
    post:
      parameters:
        - name: Accept-Language
          in: header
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
    QuoteResponse:
      type: object
      properties:
        pricePerKwhMinor:
          type: number
        currency:
          type: string
          enum: ["TRY", "USD"]
        tckn:
          type: string
        pricingModel:
          type: string
          enum: ["RESALE_ADR_0006"]
`
	res, err := ValidateGuestFlowOpenAPIReader(strings.NewReader(yaml))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	assertHasError(t, res.Errors, "Accept-Language")
	assertHasError(t, res.Errors, "Idempotency-Key")
	assertHasError(t, res.Errors, "X-Request-ID")
	assertHasError(t, res.Errors, "traceparent")
	assertHasError(t, res.Errors, "application/problem+json")
	assertHasError(t, res.Errors, "integer")
	assertHasError(t, res.Errors, "USD")
	assertHasError(t, res.Errors, "PII")
	assertHasError(t, res.Errors, "AGENCY_TR01_OPTION_E")
}

func TestRejectsUnsupportedLocaleExcessiveMarginAndIncompleteProblemDetails(t *testing.T) {
	yaml := `
openapi: "3.1.0"
jsonSchemaDialect: "https://json-schema.org/draft/2020-12/schema"
paths:
  /v1/guest/quotes:
    post:
      parameters:
        - name: Accept-Language
          in: header
          schema:
            type: string
            enum: ["tr", "en", "de", "nl", "fr"]
        - name: Idempotency-Key
          in: header
          schema:
            type: string
        - name: X-Request-ID
          in: header
          schema:
            type: string
        - name: traceparent
          in: header
          schema:
            type: string
      responses:
        "422":
          description: unprocessable
          content:
            application/problem+json:
              schema:
                type: object
                required:
                  - type
                  - title
components:
  schemas:
    QuoteResponse:
      type: object
      properties:
        marginBps:
          type: integer
          maximum: 2500
        currency:
          type: string
          enum: ["TRY"]
`
	res, err := ValidateGuestFlowOpenAPIReader(strings.NewReader(yaml))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	assertHasError(t, res.Errors, "Accept-Language enum must contain only tr/en/de/nl")
	assertHasError(t, res.Errors, "marginBps")
	assertHasError(t, res.Errors, "ProblemDetails")
	assertHasError(t, res.Errors, "EUR")
	assertHasError(t, res.Errors, "AccessChannel")
	assertHasError(t, res.Errors, "missing required operation")
}

func TestRejectsMalformedYAML(t *testing.T) {
	_, err := ValidateGuestFlowOpenAPIReader(strings.NewReader("openapi: \"3.1.0\"\n\tbad_tab: true\n"))
	if err == nil {
		t.Fatal("expected error for tab indentation in YAML")
	}

	_, err = ValidateGuestFlowOpenAPIReader(strings.NewReader("- just-a-sequence\n"))
	if err == nil {
		t.Fatal("expected error when YAML root is not a mapping")
	}

	_, err = ValidateGuestFlowOpenAPIFile(filepath.Join("does", "not", "exist.yaml"))
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestRejectsUncappedMarginAndMissingProblemDetailsFields(t *testing.T) {
	yaml := `
openapi: "3.1.0"
jsonSchemaDialect: "https://json-schema.org/draft/2020-12/schema"
paths:
  /v1/guest/quotes:
    post:
      parameters:
        - name: Accept-Language
          in: header
          required: false
          schema:
            type: string
            enum: ["tr", "en", "de", "nl", "fr"]
        - name: X-Request-ID
          in: header
          required: true
          schema:
            type: string
        - name: traceparent
          in: header
          required: true
          schema:
            type: string
        - name: Idempotency-Key
          in: header
          required: true
          schema:
            type: string
      responses:
        "201":
          description: created
        "422":
          description: unprocessable
          content:
            application/problem+json:
              schema:
                $ref: "#/components/schemas/OtherError"
components:
  schemas:
    ProblemDetails:
      type: object
      required: ["type"]
    OtherError:
      type: object
    QuoteResponse:
      type: object
      properties:
        marginBps:
          type: integer
          maximum: 2500
`
	res, err := ValidateGuestFlowOpenAPIReader(strings.NewReader(yaml))
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	assertHasError(t, res.Errors, "required: true")
	assertHasError(t, res.Errors, "tr/en/de/nl")
	assertHasError(t, res.Errors, "ProblemDetails ref")
	assertHasError(t, res.Errors, "ProblemDetails missing required field")
	assertHasError(t, res.Errors, "marginBps must set maximum <= 2000")
	assertHasError(t, res.Errors, "missing required operation GET /v1/guest/receipts/{paymentId}")
}

func TestADR0006PricingAndBandInvariants(t *testing.T) {
	// 500 kurus B2B energy + (1500 kurus non-energy / 30 kWh = 50 kurus) = 550 kurus base
	// * 1.12 margin = 616 kurus * 1.20 VAT = 739.2 -> 739 kurus (rounded half-up)
	got, err := CalculateResalePriceMinor(500, 1500, 30, 1200, 2000)
	if err != nil {
		t.Fatalf("CalculateResalePriceMinor unexpected error: %v", err)
	}
	if got != 739 {
		t.Fatalf("expected 739 minor units, got %d", got)
	}

	// Margin cap > 20% (2000 bps) must be rejected per CP-PRICE-002.
	if _, err := CalculateResalePriceMinor(500, 0, 30, 2200, 2000); err == nil {
		t.Fatal("expected error when margin exceeds 2000 bps (20%)")
	}
	if _, err := CalculateResalePriceMinor(0, 0, 30, 1200, 2000); err == nil {
		t.Fatal("expected error when B2B energy price is non-positive")
	}
	if _, err := CalculateResalePriceMinor(500, 0, 0, 1200, 2000); err == nil {
		t.Fatal("expected error when referenceSessionKwh is non-positive")
	}
	if _, err := CalculateResalePriceMinor(500, -1, 30, 1200, 2000); err == nil {
		t.Fatal("expected error when non-energy amount is negative")
	}
	if _, err := CalculateResalePriceMinor(500, 0, 30, -1, 2000); err == nil {
		t.Fatal("expected error when margin is negative")
	}
	if _, err := CalculateResalePriceMinor(500, 0, 30, 1000, -1); err == nil {
		t.Fatal("expected error when VAT is negative")
	}

	// K8 15% band check: 1000 kurus direct card -> 1150 allowed, 1180 flagged.
	if ExceedsDirectCardBand(1150, 1000) {
		t.Fatal("1150 vs 1000 (exact +15%) must not exceed 15% band")
	}
	if !ExceedsDirectCardBand(1180, 1000) {
		t.Fatal("1180 vs 1000 (+18%) must be flagged as exceeding 15% band")
	}
	if ExceedsDirectCardBand(1000, 0) {
		t.Fatal("non-positive direct card price must return false")
	}
}

func assertHasError(t *testing.T, errs []string, substr string) {
	t.Helper()
	for _, e := range errs {
		if strings.Contains(e, substr) {
			return
		}
	}
	t.Fatalf("expected error containing %q, got %v", substr, errs)
}

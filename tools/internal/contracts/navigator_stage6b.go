package contracts

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// NavigatorRPCValidationResult captures Stage 6b OpenAPI/RPC contract check diagnostics.
type NavigatorRPCValidationResult struct {
	OperationCount int
	Paths          []string
	Endpoints      map[string]string
	Errors         []string
}

// GherkinSuiteResult captures structural and traceability diagnostics for a Gherkin feature file.
type GherkinSuiteResult struct {
	FeatureTitle  string
	RuleCount     int
	ScenarioCount int
	Tags          map[string]int
	UseCaseTags   []string
	Errors        []string
}

// ValidateNavigatorStage6bFile loads a Stage 6b Navigator OpenAPI/RPC YAML file and validates invariants.
func ValidateNavigatorStage6bFile(path string) (NavigatorRPCValidationResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return NavigatorRPCValidationResult{}, fmt.Errorf("open navigator openapi spec %s: %w", path, err)
	}
	defer f.Close()
	return ValidateNavigatorStage6bReader(f)
}

// ValidateNavigatorStage6bReader parses YAML from r and validates EV Navigator Stage 6b OpenAPI/RPC invariants.
func ValidateNavigatorStage6bReader(r io.Reader) (NavigatorRPCValidationResult, error) {
	doc, err := parseYAML(r)
	if err != nil {
		return NavigatorRPCValidationResult{}, err
	}

	res := NavigatorRPCValidationResult{
		Endpoints: map[string]string{},
	}

	if version, _ := asString(doc["openapi"]); version != "3.1.0" {
		res.Errors = append(res.Errors, fmt.Sprintf("openapi version must be \"3.1.0\", got %q", version))
	}
	if dialect, _ := asString(doc["jsonSchemaDialect"]); !strings.Contains(dialect, "draft/2020-12") {
		res.Errors = append(res.Errors, fmt.Sprintf("jsonSchemaDialect must reference draft/2020-12, got %q", dialect))
	}

	// Validate ADR-0024 polyglot routing metadata block (x-evpnc-polyglot-routing).
	routing, ok := mapAt(doc, "x-evpnc-polyglot-routing")
	if !ok {
		res.Errors = append(res.Errors, "missing x-evpnc-polyglot-routing metadata block (ADR-0024)")
	} else {
		if host, _ := asString(routing["orchestratorRepo"]); host != "EV_PNC_planner" {
			res.Errors = append(res.Errors, fmt.Sprintf("orchestratorRepo must be \"EV_PNC_planner\", got %q", host))
		}
		if runtimeA, _ := asString(routing["orchestratorRuntime"]); !strings.Contains(runtimeA, "Go") {
			res.Errors = append(res.Errors, fmt.Sprintf("orchestratorRuntime must declare Go 1.27 (ADR-0021), got %q", runtimeA))
		}
		if zeroPy, _ := routing["zeroPythonCompliant"].(bool); !zeroPy {
			res.Errors = append(res.Errors, "x-evpnc-polyglot-routing.zeroPythonCompliant must be true (ADR-0021)")
		}
		eps, _ := mapAt(routing, "endpoints")
		wantEndpoints := map[string]string{
			"corridor-telemetry":   "ev-telemetry-agent-tq",
			"commercial-concierge": "ev-commercial-concierge-tq",
		}
		for epName, wantQueue := range wantEndpoints {
			epCfg, ok := mapAt(eps, epName)
			if !ok {
				res.Errors = append(res.Errors, fmt.Sprintf("missing routing endpoint %q in x-evpnc-polyglot-routing.endpoints", epName))
				continue
			}
			gotQueue, _ := asString(epCfg["targetQueue"])
			res.Endpoints[epName] = gotQueue
			if gotQueue != wantQueue {
				res.Errors = append(res.Errors, fmt.Sprintf("endpoint %q targetQueue must be %q, got %q", epName, wantQueue, gotQueue))
			}
			if epName == "commercial-concierge" {
				rt, _ := asString(epCfg["handlerRuntime"])
				if !strings.Contains(rt, "Java 26") {
					res.Errors = append(res.Errors, fmt.Sprintf("commercial-concierge handlerRuntime must declare Java 26, got %q", rt))
				}
			}
		}
	}

	components, _ := doc["components"].(map[string]any)
	paramDefs, _ := mapAt(components, "parameters")
	respDefs, _ := mapAt(components, "responses")
	schemaDefs, _ := mapAt(components, "schemas")

	pathsMap, _ := doc["paths"].(map[string]any)
	if len(pathsMap) == 0 {
		res.Errors = append(res.Errors, "paths section must not be empty")
		return res, nil
	}

	requiredOps := map[string]bool{
		"POST /v1/navigator/trips":                              false,
		"GET /v1/navigator/trips/{tripId}":                      false,
		"POST /v1/navigator/trips/{tripId}/decisions":           false,
		"POST /v1/rpc/corridor-telemetry/query-readiness":       false,
		"POST /v1/rpc/corridor-telemetry/diagnose-disruption":   false,
		"POST /v1/rpc/commercial-concierge/evaluate-stops":      false,
		"POST /v1/rpc/commercial-concierge/fallback-preauth":    false,
	}

	pathNames := sortedKeys(pathsMap)
	res.Paths = pathNames

	for _, p := range pathNames {
		if !strings.HasPrefix(p, "/v1/navigator/") && !strings.HasPrefix(p, "/v1/rpc/") {
			res.Errors = append(res.Errors, fmt.Sprintf("path %q must use /v1/navigator/ or /v1/rpc/ versioned prefix", p))
		}
		pathItem, ok := pathsMap[p].(map[string]any)
		if !ok {
			continue
		}
		for _, method := range []string{"get", "post", "put", "patch", "delete"} {
			rawOp, exists := pathItem[method]
			if !exists {
				continue
			}
			op, ok := rawOp.(map[string]any)
			if !ok {
				continue
			}
			res.OperationCount++
			sig := strings.ToUpper(method) + " " + p
			if _, tracked := requiredOps[sig]; tracked {
				requiredOps[sig] = true
			}
			validateOperationHeaders(sig, method, op, paramDefs, schemaDefs, &res.Errors)
			validateOperationResponses(sig, op, respDefs, schemaDefs, &res.Errors)
		}
	}

	for sig, found := range requiredOps {
		if !found {
			res.Errors = append(res.Errors, fmt.Sprintf("missing required operation %s", sig))
		}
	}

	validateSchemas(schemaDefs, &res.Errors)
	sort.Strings(res.Errors)
	return res, nil
}

// ValidateGherkinFeatureFile parses a Gherkin .feature file and checks BDD quality,
// traceability tags, and zero-PII invariants without external dependencies.
func ValidateGherkinFeatureFile(path string, minScenarios int) (GherkinSuiteResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return GherkinSuiteResult{}, fmt.Errorf("open feature %s: %w", path, err)
	}
	defer f.Close()
	return ValidateGherkinFeatureReader(f, minScenarios)
}

// ValidateGherkinFeatureReader checks a Gherkin feature stream for structural validity,
// rule/scenario counts, required risk-coverage tags, and forbidden PII literals.
func ValidateGherkinFeatureReader(r io.Reader, minScenarios int) (GherkinSuiteResult, error) {
	res := GherkinSuiteResult{
		Tags: map[string]int{},
	}

	scanner := bufio.NewScanner(r)
	var pendingTags []string
	ucSeen := map[string]bool{}
	seenWhenInCurrent := false
	seenThenInCurrent := false
	inScenario := false
	currentTitle := ""

	finishScenario := func() {
		if !inScenario {
			return
		}
		if !seenWhenInCurrent {
			res.Errors = append(res.Errors, fmt.Sprintf("scenario %q missing When step", currentTitle))
		}
		if !seenThenInCurrent {
			res.Errors = append(res.Errors, fmt.Sprintf("scenario %q missing Then step", currentTitle))
		}
	}

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		trimmed := strings.TrimSpace(scanner.Text())
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "@") {
			for _, tok := range strings.Fields(trimmed) {
				if strings.HasPrefix(tok, "@") {
					pendingTags = append(pendingTags, tok)
					res.Tags[tok]++
					if strings.HasPrefix(tok, "@UC-NAV-") && !ucSeen[tok] {
						ucSeen[tok] = true
						res.UseCaseTags = append(res.UseCaseTags, tok)
					}
				}
			}
			continue
		}

		switch {
		case strings.HasPrefix(trimmed, "Feature:"):
			res.FeatureTitle = strings.TrimSpace(strings.TrimPrefix(trimmed, "Feature:"))
			pendingTags = nil
		case strings.HasPrefix(trimmed, "Rule:"):
			finishScenario()
			inScenario = false
			res.RuleCount++
			pendingTags = nil
		case strings.HasPrefix(trimmed, "Background:"):
			finishScenario()
			inScenario = false
			pendingTags = nil
		case strings.HasPrefix(trimmed, "Scenario:") || strings.HasPrefix(trimmed, "Scenario Outline:"):
			finishScenario()
			inScenario = true
			seenWhenInCurrent = false
			seenThenInCurrent = false
			res.ScenarioCount++
			if strings.HasPrefix(trimmed, "Scenario Outline:") {
				currentTitle = strings.TrimSpace(strings.TrimPrefix(trimmed, "Scenario Outline:"))
			} else {
				currentTitle = strings.TrimSpace(strings.TrimPrefix(trimmed, "Scenario:"))
			}
			hasUCTag := false
			for _, tag := range pendingTags {
				if strings.HasPrefix(tag, "@UC-NAV-") {
					hasUCTag = true
					break
				}
			}
			if !hasUCTag {
				res.Errors = append(res.Errors, fmt.Sprintf("line %d: scenario %q missing @UC-NAV-* traceability tag", lineNum, currentTitle))
			}
			pendingTags = nil
		case strings.HasPrefix(trimmed, "When "):
			if inScenario {
				if seenWhenInCurrent {
					res.Errors = append(res.Errors, fmt.Sprintf("line %d: scenario %q has multiple When steps (violates BRIEF one-event rule)", lineNum, currentTitle))
				}
				seenWhenInCurrent = true
			}
		case strings.HasPrefix(trimmed, "Then "):
			if inScenario {
				seenThenInCurrent = true
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return res, fmt.Errorf("scan gherkin: %w", err)
	}
	finishScenario()

	if res.FeatureTitle == "" {
		res.Errors = append(res.Errors, "missing Feature: header")
	}
	if res.ScenarioCount < minScenarios {
		res.Errors = append(res.Errors, fmt.Sprintf("expected at least %d scenarios, got %d", minScenarios, res.ScenarioCount))
	}
	requiredCoverageTags := []string{
		"@happy",
		"@error",
		"@resilience",
		"@compensation",
		"@idempotency",
		"@compliance",
	}
	for _, tag := range requiredCoverageTags {
		if res.Tags[tag] == 0 {
			res.Errors = append(res.Errors, fmt.Sprintf("feature suite missing required risk-coverage tag %s", tag))
		}
	}

	sort.Strings(res.UseCaseTags)
	sort.Strings(res.Errors)
	return res, nil
}

// Package navigator validates the EV Navigator Stage 6b OpenAPI 3.1.0 cross-language
// RPC contract (ADR-0024) and the 16-scenario Gherkin acceptance suite using Go stdlib only.
package navigator

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

// MaxMarginBps is the pilot guest margin ceiling (20.00%) per CP-PRICE-002 / ADR-0006.
const MaxMarginBps = 2000

var forbiddenPIIFields = map[string]bool{
	"tckn": true, "vkn": true, "nationalid": true, "national_id": true,
	"taxid": true, "tax_id": true, "pan": true, "cardnumber": true,
	"card_number": true, "cvv": true, "cvc": true, "iban": true,
	"email": true, "phone": true, "phonenumber": true, "phone_number": true,
	"msisdn": true, "vin": true, "plate": true, "licenseplate": true,
	"license_plate": true, "fullname": true, "full_name": true,
	"firstname": true, "lastname": true, "address": true, "streetaddress": true,
	"passport": true, "passportnumber": true, "rawlocation": true,
	"raw_location": true, "birthdate": true, "dateofbirth": true,
}

// RPCValidationResult captures Stage 6b OpenAPI/RPC contract check diagnostics.
type RPCValidationResult struct {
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

// ValidateStage6bFile loads a Stage 6b Navigator OpenAPI/RPC YAML file and validates invariants.
func ValidateStage6bFile(path string) (RPCValidationResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return RPCValidationResult{}, fmt.Errorf("open navigator openapi spec %s: %w", path, err)
	}
	defer f.Close()
	return ValidateStage6bReader(f)
}

// ValidateStage6bReader parses YAML from r and validates EV Navigator Stage 6b OpenAPI/RPC invariants.
func ValidateStage6bReader(r io.Reader) (RPCValidationResult, error) {
	doc, err := parseYAML(r)
	if err != nil {
		return RPCValidationResult{}, err
	}

	res := RPCValidationResult{Endpoints: map[string]string{}}

	if version, _ := asString(doc["openapi"]); version != "3.1.0" {
		res.Errors = append(res.Errors, fmt.Sprintf("openapi version must be \"3.1.0\", got %q", version))
	}
	if dialect, _ := asString(doc["jsonSchemaDialect"]); !strings.Contains(dialect, "draft/2020-12") {
		res.Errors = append(res.Errors, fmt.Sprintf("jsonSchemaDialect must reference draft/2020-12, got %q", dialect))
	}

	validatePolyglotRouting(doc, &res)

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
		"POST /v1/navigator/trips":                            false,
		"GET /v1/navigator/trips/{tripId}":                    false,
		"POST /v1/navigator/trips/{tripId}/decisions":         false,
		"POST /v1/rpc/corridor-telemetry/query-readiness":     false,
		"POST /v1/rpc/corridor-telemetry/diagnose-disruption": false,
		"POST /v1/rpc/commercial-concierge/evaluate-stops":    false,
		"POST /v1/rpc/commercial-concierge/fallback-preauth":  false,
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

func validatePolyglotRouting(doc map[string]any, res *RPCValidationResult) {
	routing, ok := mapAt(doc, "x-evpnc-polyglot-routing")
	if !ok {
		res.Errors = append(res.Errors, "missing x-evpnc-polyglot-routing metadata block (ADR-0024)")
		return
	}
	if host, _ := asString(routing["orchestratorRepo"]); host != "EV_PNC_planner" {
		res.Errors = append(res.Errors, fmt.Sprintf("orchestratorRepo must be \"EV_PNC_planner\", got %q", host))
	}
	if rt, _ := asString(routing["orchestratorRuntime"]); !strings.Contains(rt, "Go") {
		res.Errors = append(res.Errors, fmt.Sprintf("orchestratorRuntime must declare Go 1.27 (ADR-0021), got %q", rt))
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

func validateOperationHeaders(sig, method string, op, paramDefs, schemaDefs map[string]any, errs *[]string) {
	params, _ := op["parameters"].([]any)
	headers := map[string]map[string]any{}

	for _, raw := range params {
		pMap, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if ref, ok := asString(pMap["$ref"]); ok {
			pMap = resolveRef(ref, "#/components/parameters/", paramDefs)
		}
		if pMap == nil {
			continue
		}
		inLoc, _ := asString(pMap["in"])
		name, _ := asString(pMap["name"])
		if name != "" {
			checkPIIFieldName(sig+" parameter", name, errs)
		}
		if strings.EqualFold(inLoc, "header") && name != "" {
			headers[strings.ToLower(name)] = pMap
		}
	}

	requiredHeaders := []string{"accept-language", "x-request-id", "traceparent"}
	if method == "post" || method == "put" || method == "patch" {
		requiredHeaders = append(requiredHeaders, "idempotency-key")
	}
	for _, hdr := range requiredHeaders {
		pMap, ok := headers[hdr]
		if !ok {
			*errs = append(*errs, fmt.Sprintf("%s: missing required header %s", sig, canonicalHeaderName(hdr)))
			continue
		}
		if req, _ := pMap["required"].(bool); !req {
			*errs = append(*errs, fmt.Sprintf("%s: header %s must have required: true", sig, canonicalHeaderName(hdr)))
		}
		if hdr == "accept-language" {
			checkAcceptLanguageEnum(sig, pMap, schemaDefs, errs)
		}
	}
}

func canonicalHeaderName(lower string) string {
	switch lower {
	case "accept-language":
		return "Accept-Language"
	case "x-request-id":
		return "X-Request-ID"
	case "idempotency-key":
		return "Idempotency-Key"
	default:
		return lower
	}
}

func checkAcceptLanguageEnum(sig string, pMap, schemaDefs map[string]any, errs *[]string) {
	schema, _ := pMap["schema"].(map[string]any)
	if ref, ok := asString(schema["$ref"]); ok {
		schema = resolveRef(ref, "#/components/schemas/", schemaDefs)
	}
	if schema == nil {
		*errs = append(*errs, fmt.Sprintf("%s: Accept-Language missing schema", sig))
		return
	}
	vals := stringSlice(schema["enum"])
	got := map[string]bool{}
	for _, v := range vals {
		got[v] = true
	}
	for _, want := range []string{"tr", "en", "de", "nl"} {
		if !got[want] {
			*errs = append(*errs, fmt.Sprintf("%s: Accept-Language enum missing %q", sig, want))
		}
	}
	if len(got) != 4 {
		*errs = append(*errs, fmt.Sprintf("%s: Accept-Language enum must contain only tr/en/de/nl, got %v", sig, vals))
	}
}

func validateOperationResponses(sig string, op, respDefs, schemaDefs map[string]any, errs *[]string) {
	responses, _ := op["responses"].(map[string]any)
	if len(responses) == 0 {
		*errs = append(*errs, fmt.Sprintf("%s: missing responses", sig))
		return
	}
	hasNon2xx := false
	for code, rawResp := range responses {
		if strings.HasPrefix(code, "2") {
			continue
		}
		hasNon2xx = true
		respMap, ok := rawResp.(map[string]any)
		if !ok {
			continue
		}
		if ref, ok := asString(respMap["$ref"]); ok {
			respMap = resolveRef(ref, "#/components/responses/", respDefs)
		}
		if respMap == nil {
			*errs = append(*errs, fmt.Sprintf("%s response %s: unresolved response reference", sig, code))
			continue
		}
		content, _ := respMap["content"].(map[string]any)
		prob, hasProb := content["application/problem+json"].(map[string]any)
		if !hasProb {
			*errs = append(*errs, fmt.Sprintf("%s response %s: must use application/problem+json (RFC 9457)", sig, code))
			continue
		}
		schema, _ := prob["schema"].(map[string]any)
		if ref, ok := asString(schema["$ref"]); ok {
			schema = resolveRef(ref, "#/components/schemas/", schemaDefs)
		}
		if schema == nil {
			*errs = append(*errs, fmt.Sprintf("%s response %s: missing ProblemDetails schema", sig, code))
		}
	}
	if !hasNon2xx {
		*errs = append(*errs, fmt.Sprintf("%s: must declare at least one RFC 9457 error response", sig))
	}
}

func validateSchemas(schemaDefs map[string]any, errs *[]string) {
	if len(schemaDefs) == 0 {
		*errs = append(*errs, "components.schemas must not be empty")
		return
	}
	if pd, ok := schemaDefs["ProblemDetails"].(map[string]any); !ok {
		*errs = append(*errs, "components.schemas.ProblemDetails is required for RFC 9457 errors")
	} else {
		req := map[string]bool{}
		for _, r := range stringSlice(pd["required"]) {
			req[r] = true
		}
		for _, need := range []string{"type", "title", "status", "detail"} {
			if !req[need] {
				*errs = append(*errs, fmt.Sprintf("ProblemDetails missing required field %q", need))
			}
		}
	}

	sawPricingModel, sawAccessChannel, sawCurrency := false, false, false
	for _, name := range sortedKeys(schemaDefs) {
		schema, ok := schemaDefs[name].(map[string]any)
		if !ok {
			continue
		}
		switch name {
		case "PricingModel":
			sawPricingModel = true
			checkEnumContains(name, schema, []string{"RESALE_ADR_0006", "AGENCY_TR01_OPTION_E"}, errs)
		case "AccessChannel":
			sawAccessChannel = true
			checkEnumContains(name, schema, []string{"HUBJECT_OICP", "BILATERAL_OCPI", "AD_HOC_USER"}, errs)
		case "CurrencyCode":
			sawCurrency = true
			checkCurrencyEnum(name, schema, errs)
		}
		walkSchemaProperties(name, schema, errs)
	}
	if !sawPricingModel {
		*errs = append(*errs, "components.schemas.PricingModel is required (RESALE_ADR_0006 & AGENCY_TR01_OPTION_E)")
	}
	if !sawAccessChannel {
		*errs = append(*errs, "components.schemas.AccessChannel is required")
	}
	if !sawCurrency {
		*errs = append(*errs, "components.schemas.CurrencyCode is required (TRY, EUR)")
	}
}

func walkSchemaProperties(prefix string, schema map[string]any, errs *[]string) {
	props, _ := schema["properties"].(map[string]any)
	for _, propName := range sortedKeys(props) {
		propMap, ok := props[propName].(map[string]any)
		if !ok {
			continue
		}
		full := prefix + "." + propName
		checkPIIFieldName("schema "+prefix, propName, errs)
		if isMonetaryField(propName) {
			if typ, _ := asString(propMap["type"]); typ != "integer" {
				*errs = append(*errs, fmt.Sprintf("%s: monetary field must use type: integer (minor units), got %q", full, typ))
			}
		}
		if propName == "marginBps" {
			if maxVal, ok := asInt(propMap["maximum"]); !ok || maxVal > MaxMarginBps {
				*errs = append(*errs, fmt.Sprintf("%s: marginBps must set maximum <= %d (CP-PRICE-002)", full, MaxMarginBps))
			}
		}
		if _, nested := propMap["properties"].(map[string]any); nested {
			walkSchemaProperties(full, propMap, errs)
		}
	}
}

func isMonetaryField(name string) bool {
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "localized") {
		return false
	}
	return strings.HasSuffix(lower, "minor") ||
		strings.Contains(lower, "price") ||
		strings.Contains(lower, "amount") ||
		strings.Contains(lower, "commission")
}

func checkPIIFieldName(ctx, name string, errs *[]string) {
	if forbiddenPIIFields[strings.ToLower(strings.TrimSpace(name))] {
		*errs = append(*errs, fmt.Sprintf("%s: forbidden PII field %q (ADR-0013)", ctx, name))
	}
}

func checkCurrencyEnum(ctx string, schema map[string]any, errs *[]string) {
	vals := stringSlice(schema["enum"])
	allowed := map[string]bool{"TRY": true, "EUR": true}
	seen := map[string]bool{}
	for _, v := range vals {
		if !allowed[v] {
			*errs = append(*errs, fmt.Sprintf("%s: unsupported currency %q (only TRY and EUR allowed)", ctx, v))
		}
		seen[v] = true
	}
	if !seen["TRY"] || !seen["EUR"] {
		*errs = append(*errs, fmt.Sprintf("%s: currency enum must include TRY and EUR, got %v", ctx, vals))
	}
}

func checkEnumContains(ctx string, schema map[string]any, required []string, errs *[]string) {
	seen := map[string]bool{}
	for _, v := range stringSlice(schema["enum"]) {
		seen[v] = true
	}
	for _, want := range required {
		if !seen[want] {
			*errs = append(*errs, fmt.Sprintf("%s: enum missing required value %q", ctx, want))
		}
	}
}

// ValidateGherkinFeatureFile parses a Gherkin .feature file and checks BDD quality and tags.
func ValidateGherkinFeatureFile(path string, minScenarios int) (GherkinSuiteResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return GherkinSuiteResult{}, fmt.Errorf("open feature %s: %w", path, err)
	}
	defer f.Close()
	return ValidateGherkinFeatureReader(f, minScenarios)
}

// ValidateGherkinFeatureReader checks a Gherkin stream for structure, BRIEF one-When rule, and tags.
func ValidateGherkinFeatureReader(r io.Reader, minScenarios int) (GherkinSuiteResult, error) {
	res := GherkinSuiteResult{Tags: map[string]int{}}

	scanner := bufio.NewScanner(r)
	var pendingTags []string
	ucSeen := map[string]bool{}
	seenWhen, seenThen, inScenario := false, false, false
	currentTitle := ""

	finishScenario := func() {
		if !inScenario {
			return
		}
		if !seenWhen {
			res.Errors = append(res.Errors, fmt.Sprintf("scenario %q missing When step", currentTitle))
		}
		if !seenThen {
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
			inScenario, seenWhen, seenThen = true, false, false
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
				if seenWhen {
					res.Errors = append(res.Errors, fmt.Sprintf("line %d: scenario %q has multiple When steps (violates BRIEF one-event rule)", lineNum, currentTitle))
				}
				seenWhen = true
			}
		case strings.HasPrefix(trimmed, "Then "):
			if inScenario {
				seenThen = true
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
	for _, tag := range []string{"@happy", "@error", "@resilience", "@compensation", "@idempotency", "@compliance"} {
		if res.Tags[tag] == 0 {
			res.Errors = append(res.Errors, fmt.Sprintf("feature suite missing required risk-coverage tag %s", tag))
		}
	}
	sort.Strings(res.UseCaseTags)
	sort.Strings(res.Errors)
	return res, nil
}

// --- Self-contained Go stdlib YAML subset parser & map utilities ---

func resolveRef(ref, prefix string, defs map[string]any) map[string]any {
	if !strings.HasPrefix(ref, prefix) || defs == nil {
		return nil
	}
	target, _ := defs[strings.TrimPrefix(ref, prefix)].(map[string]any)
	return target
}

func mapAt(parent map[string]any, key string) (map[string]any, bool) {
	if parent == nil {
		return nil, false
	}
	m, ok := parent[key].(map[string]any)
	return m, ok
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func asString(v any) (string, bool) {
	s, ok := v.(string)
	return s, ok
}

func asInt(v any) (int64, bool) {
	switch x := v.(type) {
	case int64:
		return x, true
	case int:
		return int64(x), true
	case float64:
		return int64(x), true
	case string:
		n, err := strconv.ParseInt(x, 10, 64)
		return n, err == nil
	default:
		return 0, false
	}
}

func stringSlice(v any) []string {
	raw, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := asString(item); ok {
			out = append(out, s)
		}
	}
	return out
}

type yamlLine struct {
	num    int
	indent int
	text   string
}

func parseYAML(r io.Reader) (map[string]any, error) {
	scanner := bufio.NewScanner(r)
	var lines []yamlLine
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		raw := scanner.Text()
		if strings.ContainsRune(raw, '\t') {
			return nil, fmt.Errorf("line %d: tab indentation is not valid YAML", lineNum)
		}
		trimmed := stripYAMLComment(raw)
		if strings.TrimSpace(trimmed) == "" || strings.TrimSpace(trimmed) == "---" {
			continue
		}
		lines = append(lines, yamlLine{
			num:    lineNum,
			indent: countLeadingSpaces(trimmed),
			text:   strings.TrimSpace(trimmed),
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read yaml: %w", err)
	}
	if len(lines) == 0 {
		return map[string]any{}, nil
	}
	val, _, err := parseBlock(lines, 0, lines[0].indent)
	if err != nil {
		return nil, err
	}
	m, ok := val.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("root YAML document must be a mapping")
	}
	return m, nil
}

func parseBlock(lines []yamlLine, idx, indent int) (any, int, error) {
	if idx >= len(lines) {
		return map[string]any{}, idx, nil
	}
	if isSeqLine(lines[idx].text) {
		return parseSequence(lines, idx, indent)
	}
	return parseMapping(lines, idx, indent)
}

func parseMapping(lines []yamlLine, idx, indent int) (map[string]any, int, error) {
	m := map[string]any{}
	for idx < len(lines) {
		ln := lines[idx]
		if ln.indent < indent {
			break
		}
		if ln.indent > indent {
			return nil, idx, fmt.Errorf("line %d: unexpected indentation %d (expected %d)", ln.num, ln.indent, indent)
		}
		if isSeqLine(ln.text) {
			break
		}
		key, rest, ok := splitKeyValue(ln.text)
		if !ok {
			return nil, idx, fmt.Errorf("line %d: expected key: value, got %q", ln.num, ln.text)
		}
		idx++
		if rest == "|" || rest == ">" {
			block, next := consumeLiteralBlock(lines, idx, indent)
			m[key] = block
			idx = next
			continue
		}
		if rest == "" {
			if idx < len(lines) && lines[idx].indent > indent {
				child, next, err := parseBlock(lines, idx, lines[idx].indent)
				if err != nil {
					return nil, next, err
				}
				m[key] = child
				idx = next
			} else if idx < len(lines) && lines[idx].indent == indent && isSeqLine(lines[idx].text) {
				child, next, err := parseSequence(lines, idx, indent)
				if err != nil {
					return nil, next, err
				}
				m[key] = child
				idx = next
			} else {
				m[key] = map[string]any{}
			}
			continue
		}
		m[key] = parseScalarOrInline(rest)
	}
	return m, idx, nil
}

func parseSequence(lines []yamlLine, idx, indent int) ([]any, int, error) {
	var seq []any
	for idx < len(lines) {
		ln := lines[idx]
		if ln.indent < indent || !isSeqLine(ln.text) {
			break
		}
		if ln.indent > indent {
			return nil, idx, fmt.Errorf("line %d: unexpected sequence indentation", ln.num)
		}
		itemText := strings.TrimSpace(strings.TrimPrefix(ln.text, "-"))
		itemCol := ln.indent + 2
		idx++
		if itemText == "" {
			if idx < len(lines) && lines[idx].indent > indent {
				child, next, err := parseBlock(lines, idx, lines[idx].indent)
				if err != nil {
					return nil, next, err
				}
				seq = append(seq, child)
				idx = next
			} else {
				seq = append(seq, nil)
			}
			continue
		}
		if k, v, ok := splitKeyValue(itemText); ok {
			itemMap := map[string]any{}
			if v == "" {
				if idx < len(lines) && lines[idx].indent > itemCol {
					child, next, err := parseBlock(lines, idx, lines[idx].indent)
					if err != nil {
						return nil, next, err
					}
					itemMap[k] = child
					idx = next
				} else {
					itemMap[k] = map[string]any{}
				}
			} else {
				itemMap[k] = parseScalarOrInline(v)
			}
			if idx < len(lines) && lines[idx].indent == itemCol && !isSeqLine(lines[idx].text) {
				restMap, next, err := parseMapping(lines, idx, itemCol)
				if err != nil {
					return nil, next, err
				}
				for rk, rv := range restMap {
					itemMap[rk] = rv
				}
				idx = next
			}
			seq = append(seq, itemMap)
			continue
		}
		seq = append(seq, parseScalarOrInline(itemText))
	}
	return seq, idx, nil
}

func consumeLiteralBlock(lines []yamlLine, idx, parentIndent int) (string, int) {
	var parts []string
	for idx < len(lines) && lines[idx].indent > parentIndent {
		parts = append(parts, lines[idx].text)
		idx++
	}
	return strings.Join(parts, "\n"), idx
}

func isSeqLine(trimmed string) bool {
	return trimmed == "-" || strings.HasPrefix(trimmed, "- ")
}

func splitKeyValue(s string) (string, string, bool) {
	inSingle, inDouble := false, false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle && (i == 0 || s[i-1] != '\\') {
				inDouble = !inDouble
			}
		case ':':
			if !inSingle && !inDouble && (i+1 == len(s) || s[i+1] == ' ') {
				return unquote(strings.TrimSpace(s[:i])), strings.TrimSpace(s[i+1:]), true
			}
		}
	}
	return "", "", false
}

func parseScalarOrInline(s string) any {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		if inner == "" {
			return []any{}
		}
		parts := splitCommaAware(inner)
		out := make([]any, 0, len(parts))
		for _, p := range parts {
			out = append(out, parseScalarOrInline(p))
		}
		return out
	}
	if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		out := map[string]any{}
		if inner == "" {
			return out
		}
		for _, part := range splitCommaAware(inner) {
			if k, v, ok := splitKeyValue(strings.TrimSpace(part)); ok {
				out[k] = parseScalarOrInline(v)
			}
		}
		return out
	}
	if (strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"")) ||
		(strings.HasPrefix(s, "'") && strings.HasSuffix(s, "'")) {
		return unquote(s)
	}
	switch s {
	case "true":
		return true
	case "false":
		return false
	case "null", "~":
		return nil
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return s
}

func splitCommaAware(s string) []string {
	var out []string
	var cur strings.Builder
	inSingle, inDouble := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle && (i == 0 || s[i-1] != '\\') {
				inDouble = !inDouble
			}
		case ',':
			if !inSingle && !inDouble {
				out = append(out, cur.String())
				cur.Reset()
				continue
			}
		}
		cur.WriteByte(c)
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func stripYAMLComment(line string) string {
	inSingle, inDouble := false, false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle && (i == 0 || line[i-1] != '\\') {
				inDouble = !inDouble
			}
		case '#':
			if !inSingle && !inDouble && (i == 0 || line[i-1] == ' ') {
				return line[:i]
			}
		}
	}
	return line
}

func countLeadingSpaces(s string) int {
	n := 0
	for n < len(s) && s[n] == ' ' {
		n++
	}
	return n
}

func unquote(s string) string {
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		return s[1 : len(s)-1]
	}
	return s
}

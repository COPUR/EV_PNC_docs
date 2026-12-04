// Package contracts validates OpenAPI 3.1 service contracts and pricing invariants for EV_PNC.
package contracts

import (
	"bufio"
	"fmt"
	"io"
	"math/big"
	"os"
	"sort"
	"strconv"
	"strings"
)

// MaxMarginBps is the pilot margin ceiling (20.00%) until TR-06 confirms tier rules (CP-PRICE-002).
const MaxMarginBps = 2000

// DirectCardBandMaxBps is the maximum allowed spread (+15.00%) above CPO direct card price (K8).
const DirectCardBandMaxBps = 1500

// ValidationResult captures contract check diagnostics and operation counts.
type ValidationResult struct {
	OperationCount int
	Paths          []string
	Errors         []string
}

var forbiddenPIIFields = map[string]bool{
	"tckn":            true,
	"vkn":             true,
	"nationalid":      true,
	"national_id":     true,
	"taxid":           true,
	"tax_id":          true,
	"pan":             true,
	"cardnumber":      true,
	"card_number":     true,
	"cvv":             true,
	"cvc":             true,
	"iban":            true,
	"email":           true,
	"phone":           true,
	"phonenumber":     true,
	"phone_number":    true,
	"msisdn":          true,
	"vin":             true,
	"plate":           true,
	"licenseplate":    true,
	"license_plate":   true,
	"fullname":        true,
	"full_name":       true,
	"firstname":       true,
	"lastname":        true,
	"address":         true,
	"streetaddress":   true,
	"passport":        true,
	"passportnumber":  true,
	"rawlocation":     true,
	"raw_location":    true,
	"birthdate":       true,
	"dateofbirth":     true,
}

// ValidateGuestFlowOpenAPIFile loads an OpenAPI YAML file and validates guest-flow invariants.
func ValidateGuestFlowOpenAPIFile(path string) (ValidationResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return ValidationResult{}, fmt.Errorf("open openapi spec %s: %w", path, err)
	}
	defer f.Close()
	return ValidateGuestFlowOpenAPIReader(f)
}

// ValidateGuestFlowOpenAPIReader parses YAML from r and validates guest-flow invariants.
func ValidateGuestFlowOpenAPIReader(r io.Reader) (ValidationResult, error) {
	doc, err := parseYAML(r)
	if err != nil {
		return ValidationResult{}, err
	}

	var res ValidationResult

	if version, _ := asString(doc["openapi"]); version != "3.1.0" {
		res.Errors = append(res.Errors, fmt.Sprintf("openapi version must be \"3.1.0\", got %q", version))
	}

	if dialect, _ := asString(doc["jsonSchemaDialect"]); !strings.Contains(dialect, "draft/2020-12") {
		res.Errors = append(res.Errors, fmt.Sprintf("jsonSchemaDialect must reference draft/2020-12, got %q", dialect))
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
		"GET /v1/guest/evses/{evseUid}/channel": false,
		"POST /v1/guest/quotes":                 false,
		"POST /v1/guest/preauthorizations":      false,
		"GET /v1/guest/receipts/{paymentId}":    false,
	}

	pathNames := sortedKeys(pathsMap)
	res.Paths = pathNames

	for _, p := range pathNames {
		if !strings.HasPrefix(p, "/v1/guest/") {
			res.Errors = append(res.Errors, fmt.Sprintf("path %q must use /v1/guest/ major-versioned prefix", p))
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

// CalculateResalePriceMinor computes VAT-inclusive TL/kWh (or EUR/kWh) price in integer minor units
// using the ADR-0006 formula with half-up rounding:
// guest_price = (b2bEnergyMinor + nonEnergyTotalMinor / referenceSessionKwh) * (1 + margin) * (1 + vat).
func CalculateResalePriceMinor(b2bEnergyMinor, nonEnergyTotalMinor, referenceSessionKwh, marginBps, vatBps int64) (int64, error) {
	if b2bEnergyMinor <= 0 {
		return 0, fmt.Errorf("b2bEnergyMinor must be positive, got %d", b2bEnergyMinor)
	}
	if nonEnergyTotalMinor < 0 {
		return 0, fmt.Errorf("nonEnergyTotalMinor must be non-negative, got %d", nonEnergyTotalMinor)
	}
	if referenceSessionKwh <= 0 {
		return 0, fmt.Errorf("referenceSessionKwh must be positive, got %d", referenceSessionKwh)
	}
	if marginBps < 0 || marginBps > MaxMarginBps {
		return 0, fmt.Errorf("marginBps %d outside allowed range [0, %d] (CP-PRICE-002)", marginBps, MaxMarginBps)
	}
	if vatBps < 0 {
		return 0, fmt.Errorf("vatBps must be non-negative, got %d", vatBps)
	}

	// Exact rational calculation:
	// ((b2bEnergyMinor * refKwh + nonEnergyTotalMinor) * (10000 + marginBps) * (10000 + vatBps))
	// divided by (refKwh * 10000 * 10000), rounded half-up.
	num := new(big.Int).SetInt64(b2bEnergyMinor)
	num.Mul(num, big.NewInt(referenceSessionKwh))
	num.Add(num, big.NewInt(nonEnergyTotalMinor))
	num.Mul(num, big.NewInt(10000+marginBps))
	num.Mul(num, big.NewInt(10000+vatBps))

	den := new(big.Int).SetInt64(referenceSessionKwh)
	den.Mul(den, big.NewInt(10000*10000))

	halfDen := new(big.Int).Div(den, big.NewInt(2))
	num.Add(num, halfDen)
	num.Div(num, den)
	return num.Int64(), nil
}

// ExceedsDirectCardBand reports whether guestPriceMinor exceeds directCardPriceMinor by more than 15% (K8).
func ExceedsDirectCardBand(guestPriceMinor, directCardPriceMinor int64) bool {
	if directCardPriceMinor <= 0 {
		return false
	}
	// guestPrice * 10000 > directCardPrice * (10000 + 1500)
	return guestPriceMinor*10000 > directCardPriceMinor*(10000+DirectCardBandMaxBps)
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
			if ref != "#/components/schemas/ProblemDetails" {
				*errs = append(*errs, fmt.Sprintf("%s response %s: expected ProblemDetails ref, got %s", sig, code, ref))
			}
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

	// Verify ProblemDetails schema completeness.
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

	sawPricingModel := false
	sawAccessChannel := false
	sawCurrency := false

	for _, name := range sortedKeys(schemaDefs) {
		schema, ok := schemaDefs[name].(map[string]any)
		if !ok {
			continue
		}
		if name == "PricingModel" {
			sawPricingModel = true
			checkEnumContains(name, schema, []string{"RESALE_ADR_0006", "AGENCY_TR01_OPTION_E"}, errs)
		}
		if name == "AccessChannel" {
			sawAccessChannel = true
			checkEnumContains(name, schema, []string{"HUBJECT_OICP", "BILATERAL_OCPI", "AD_HOC_USER"}, errs)
		}
		if name == "CurrencyCode" {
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
			typ, _ := asString(propMap["type"])
			if typ != "integer" {
				*errs = append(*errs, fmt.Sprintf("%s: monetary field must use type: integer (minor units), got %q", full, typ))
			}
		}
		if strings.EqualFold(propName, "currency") || strings.EqualFold(propName, "billingCurrency") || strings.EqualFold(propName, "displayCurrency") {
			if _, hasEnum := propMap["enum"]; hasEnum {
				checkCurrencyEnum(full, propMap, errs)
			}
		}
		if propName == "pricingModel" {
			if _, hasEnum := propMap["enum"]; hasEnum {
				checkEnumContains(full, propMap, []string{"RESALE_ADR_0006", "AGENCY_TR01_OPTION_E"}, errs)
			}
		}
		if propName == "marginBps" {
			if maxVal, ok := asInt(propMap["maximum"]); !ok || maxVal > MaxMarginBps {
				*errs = append(*errs, fmt.Sprintf("%s: marginBps must set maximum <= %d (CP-PRICE-002)", full, MaxMarginBps))
			}
		}
		if _, nestedProps := propMap["properties"].(map[string]any); nestedProps {
			walkSchemaProperties(full, propMap, errs)
		}
	}
}

func isMonetaryField(name string) bool {
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "localized") {
		return false
	}
	if strings.HasSuffix(lower, "minor") {
		return true
	}
	return strings.Contains(lower, "price") ||
		strings.Contains(lower, "amount") ||
		strings.Contains(lower, "commission")
}

func checkPIIFieldName(ctx, name string, errs *[]string) {
	norm := strings.ToLower(strings.TrimSpace(name))
	if forbiddenPIIFields[norm] {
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
	vals := stringSlice(schema["enum"])
	seen := map[string]bool{}
	for _, v := range vals {
		seen[v] = true
	}
	for _, want := range required {
		if !seen[want] {
			*errs = append(*errs, fmt.Sprintf("%s: enum missing required value %q", ctx, want))
		}
	}
}

func resolveRef(ref, prefix string, defs map[string]any) map[string]any {
	if !strings.HasPrefix(ref, prefix) || defs == nil {
		return nil
	}
	key := strings.TrimPrefix(ref, prefix)
	target, _ := defs[key].(map[string]any)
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
	if v == nil {
		return "", false
	}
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

// --- Pure Go stdlib YAML subset parser ---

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
		indent := countLeadingSpaces(trimmed)
		lines = append(lines, yamlLine{
			num:    lineNum,
			indent: indent,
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
	blockIndent := -1
	for idx < len(lines) {
		ln := lines[idx]
		if ln.indent <= parentIndent {
			break
		}
		if blockIndent < 0 {
			blockIndent = ln.indent
		}
		parts = append(parts, ln.text)
		idx++
	}
	return strings.Join(parts, "\n"), idx
}

func isSeqLine(trimmed string) bool {
	return trimmed == "-" || strings.HasPrefix(trimmed, "- ")
}

func splitKeyValue(s string) (string, string, bool) {
	inSingle := false
	inDouble := false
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
			if !inSingle && !inDouble {
				if i+1 == len(s) || s[i+1] == ' ' {
					key := unquote(strings.TrimSpace(s[:i]))
					val := strings.TrimSpace(s[i+1:])
					return key, val, true
				}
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

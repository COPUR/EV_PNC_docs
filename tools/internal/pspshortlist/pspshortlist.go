// Package pspshortlist validates the PLT-17 (P0-11) PSP pre-authorization and
// capture comparison dataset (docs/compliance/plt-17-psp-comparison.csv) and
// companion shortlist specification (docs/compliance/plt-17-psp-preauth-capture-shortlist.md).
package pspshortlist

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	mandatoryNamedPSPs = []string{"masterpass", "iyzico", "paytr"}

	expectedHeader = []string{
		"psp_id",
		"display_name",
		"law_6493_licensed",
		"preauth_capture",
		"split_payouts",
		"foreign_cards_3ds",
		"tokenization",
		"domestic_fee_bps_range",
		"foreign_fee_bps_range",
		"fixed_fee_kurus",
		"settlement_lag",
		"selection_role",
		"evidence_label",
		"notes",
	}

	bpsRangePattern = regexp.MustCompile(`^([0-9]{1,4})-([0-9]{1,4})$`)
	emailPattern    = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
)

// Row represents a candidate PSP comparison entry in plt-17-psp-comparison.csv.
type Row struct {
	PSPID               string
	DisplayName         string
	Law6493Licensed     string
	PreauthCapture      string
	SplitPayouts        string
	ForeignCards3DS     string
	Tokenization        string
	DomesticFeeBpsRange string
	ForeignFeeBpsRange  string
	FixedFeeKurus       int
	SettlementLag       string
	SelectionRole       string
	EvidenceLabel       string
	Notes               string
}

// ValidationResult aggregates parsed rows, selected primary/fallback IDs, and diagnostics.
type ValidationResult struct {
	Rows        []Row
	PrimaryPSP  string
	FallbackPSP string
	Errors      []string
}

// ValidateFiles validates the CSV file and optional Markdown specification file on disk.
func ValidateFiles(csvPath, specPath string) (*ValidationResult, error) {
	cf, err := os.Open(csvPath)
	if err != nil {
		return nil, fmt.Errorf("open PSP comparison CSV: %w", err)
	}
	defer cf.Close()

	var specReader io.Reader
	if strings.TrimSpace(specPath) != "" {
		sf, err := os.Open(specPath)
		if err != nil {
			return nil, fmt.Errorf("open PSP shortlist spec: %w", err)
		}
		defer sf.Close()
		specReader = sf
	}
	return Validate(cf, specReader)
}

// Validate parses and validates the PSP shortlist CSV and optional companion Markdown stream.
func Validate(csvReader io.Reader, specReader io.Reader) (*ValidationResult, error) {
	cr := csv.NewReader(csvReader)
	cr.FieldsPerRecord = len(expectedHeader)

	header, err := cr.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("PSP comparison CSV is empty")
		}
		return nil, fmt.Errorf("read CSV header: %w", err)
	}
	for i := range header {
		h := strings.TrimSpace(header[i])
		if i == 0 {
			h = strings.TrimPrefix(h, "\uFEFF")
		}
		header[i] = h
	}
	if !slices.Equal(header, expectedHeader) {
		return nil, fmt.Errorf("invalid CSV header: got %v, want %v", header, expectedHeader)
	}

	res := &ValidationResult{}
	seen := make(map[string]Row)
	var primaries, fallbacks []Row

	lineNum := 1
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read CSV row %d: %w", lineNum+1, err)
		}
		lineNum++

		fixedKurus, fixedErr := strconv.Atoi(strings.TrimSpace(rec[9]))
		row := Row{
			PSPID:               strings.ToLower(strings.TrimSpace(rec[0])),
			DisplayName:         strings.TrimSpace(rec[1]),
			Law6493Licensed:     strings.TrimSpace(rec[2]),
			PreauthCapture:      strings.TrimSpace(rec[3]),
			SplitPayouts:        strings.TrimSpace(rec[4]),
			ForeignCards3DS:     strings.TrimSpace(rec[5]),
			Tokenization:        strings.TrimSpace(rec[6]),
			DomesticFeeBpsRange: strings.TrimSpace(rec[7]),
			ForeignFeeBpsRange:  strings.TrimSpace(rec[8]),
			FixedFeeKurus:       fixedKurus,
			SettlementLag:       strings.TrimSpace(rec[10]),
			SelectionRole:       strings.TrimSpace(rec[11]),
			EvidenceLabel:       strings.TrimSpace(rec[12]),
			Notes:               strings.TrimSpace(rec[13]),
		}
		res.Rows = append(res.Rows, row)
		prefix := fmt.Sprintf("row %d (%s)", lineNum, row.PSPID)

		if row.PSPID == "" || row.DisplayName == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: psp_id and display_name must not be empty", prefix))
		}
		if _, dup := seen[row.PSPID]; dup {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: duplicate psp_id %q", prefix, row.PSPID))
		}
		seen[row.PSPID] = row

		if !slices.Contains([]string{"yes", "no", "via_acquirer"}, row.Law6493Licensed) {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid law_6493_licensed %q", prefix, row.Law6493Licensed))
		}
		for _, capCheck := range []struct{ field, val string }{
			{"preauth_capture", row.PreauthCapture},
			{"split_payouts", row.SplitPayouts},
			{"foreign_cards_3ds", row.ForeignCards3DS},
			{"tokenization", row.Tokenization},
		} {
			if !slices.Contains([]string{"supported", "unsupported", "via_acquirer"}, capCheck.val) {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid %s %q", prefix, capCheck.field, capCheck.val))
			}
		}

		if !validFeeBand(row.DomesticFeeBpsRange) {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid domestic_fee_bps_range %q", prefix, row.DomesticFeeBpsRange))
		}
		if !validFeeBand(row.ForeignFeeBpsRange) {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid foreign_fee_bps_range %q", prefix, row.ForeignFeeBpsRange))
		}
		if fixedErr != nil || fixedKurus < 0 || fixedKurus > 5000 {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid fixed_fee_kurus %q", prefix, rec[9]))
		}
		if row.SettlementLag == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: settlement_lag must not be empty", prefix))
		}
		if !slices.Contains([]string{"primary", "fallback", "benchmark", "wallet_vault_only", "rejected"}, row.SelectionRole) {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid selection_role %q", prefix, row.SelectionRole))
		}
		if !slices.Contains([]string{"F", "K", "I", "U"}, row.EvidenceLabel) {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid evidence_label %q (want F, K, I, or U)", prefix, row.EvidenceLabel))
		}
		if emailPattern.MatchString(row.Notes) || strings.Contains(strings.ToLower(row.Notes), "mailto:") {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: notes must not contain personal e-mail addresses", prefix))
		}

		if row.SelectionRole == "primary" {
			primaries = append(primaries, row)
		}
		if row.SelectionRole == "fallback" {
			fallbacks = append(fallbacks, row)
		}
	}

	if len(res.Rows) < 4 {
		res.Errors = append(res.Errors, fmt.Sprintf("comparison must include at least 4 candidate PSPs (Masterpass, iyzico, PayTR, and >= 1 more), got %d", len(res.Rows)))
	}
	for _, reqID := range mandatoryNamedPSPs {
		if _, ok := seen[reqID]; !ok {
			res.Errors = append(res.Errors, fmt.Sprintf("missing mandatory named candidate %q", reqID))
		}
	}

	if len(primaries) != 1 {
		res.Errors = append(res.Errors, fmt.Sprintf("must select exactly one primary PSP, found %d", len(primaries)))
	} else {
		validateSelectedPSP(res, "primary", primaries[0])
		res.PrimaryPSP = primaries[0].PSPID
	}

	if len(fallbacks) != 1 {
		res.Errors = append(res.Errors, fmt.Sprintf("must select exactly one fallback PSP, found %d", len(fallbacks)))
	} else {
		validateSelectedPSP(res, "fallback", fallbacks[0])
		res.FallbackPSP = fallbacks[0].PSPID
	}

	if specReader != nil {
		rawSpec, err := io.ReadAll(specReader)
		if err != nil {
			return nil, fmt.Errorf("read spec markdown: %w", err)
		}
		specText := string(rawSpec)
		lowerSpec := strings.ToLower(specText)
		if emailPattern.MatchString(specText) || strings.Contains(lowerSpec, "mailto:") {
			res.Errors = append(res.Errors, "spec markdown must not contain personal e-mail addresses")
		}
		for _, token := range []string{"pre-auth", "split", "3ds", "tokenization", "6493"} {
			if !strings.Contains(lowerSpec, token) {
				res.Errors = append(res.Errors, fmt.Sprintf("spec markdown missing required topic %q", token))
			}
		}
		if res.PrimaryPSP != "" && !strings.Contains(lowerSpec, res.PrimaryPSP) {
			res.Errors = append(res.Errors, fmt.Sprintf("spec markdown does not mention selected primary PSP %q", res.PrimaryPSP))
		}
		if res.FallbackPSP != "" && !strings.Contains(lowerSpec, res.FallbackPSP) {
			res.Errors = append(res.Errors, fmt.Sprintf("spec markdown does not mention selected fallback PSP %q", res.FallbackPSP))
		}
	}

	return res, nil
}

func validateSelectedPSP(res *ValidationResult, role string, row Row) {
	if row.Law6493Licensed != "yes" {
		res.Errors = append(res.Errors, fmt.Sprintf("%s PSP %q must have law_6493_licensed=yes", role, row.PSPID))
	}
	for _, reqCap := range []struct{ name, val string }{
		{"preauth_capture", row.PreauthCapture},
		{"split_payouts", row.SplitPayouts},
		{"foreign_cards_3ds", row.ForeignCards3DS},
		{"tokenization", row.Tokenization},
	} {
		if reqCap.val != "supported" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s PSP %q must support %s (got %q)", role, row.PSPID, reqCap.name, reqCap.val))
		}
	}
}

func validFeeBand(val string) bool {
	if val == "acquirer_passthrough" {
		return true
	}
	m := bpsRangePattern.FindStringSubmatch(val)
	if m == nil {
		return false
	}
	lo, err1 := strconv.Atoi(m[1])
	hi, err2 := strconv.Atoi(m[2])
	return err1 == nil && err2 == nil && lo > 0 && lo <= hi && hi <= 2000
}

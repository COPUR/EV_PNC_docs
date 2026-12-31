// Package toggtrugo validates the PLT-27 (TR-11) Togg and Trugo ISO 15118-2
// Plug&Charge, Hubject PCP (WMI NL1 / PCID), and Trugo EVSE V2G Root CA trust
// verification register and companion specification feeding Gate K3.
package toggtrugo

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

const (
	// ToggWMI is Togg's official 3-character World Manufacturer Identifier under ISO 3779.
	ToggWMI = "NL1"

	CheckQ1AutoCharge   = "TR11-Q1-AUTOCHARGE"
	CheckQ2ToggPCP      = "TR11-Q2-TOGG-PCP"
	CheckQ3TrugoV2GRoot = "TR11-Q3-TRUGO-V2G-ROOT"
)

var (
	reWMI   = regexp.MustCompile(`^[A-Z0-9]{3}$`)
	reDate  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	reEmail = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)

	requiredColumns = []string{
		"check_id",
		"question_topic",
		"subject",
		"counterparty",
		"technical_finding",
		"wmi_code",
		"pcp_enrolled",
		"v2g_root_trusted",
		"verification_status",
		"evidence_label",
		"evidence_ref",
		"k3_feeds",
		"pilot_pnc_promise",
		"owner",
		"updated_date",
	}

	requiredChecks = []string{
		CheckQ1AutoCharge,
		CheckQ2ToggPCP,
		CheckQ3TrugoV2GRoot,
	}

	knownChecks = map[string]bool{
		CheckQ1AutoCharge:   true,
		CheckQ2ToggPCP:      true,
		CheckQ3TrugoV2GRoot: true,
	}

	validFindings = map[string]bool{
		"evccid_mac_autocharge_not_iso15118_pnc":   true,
		"pending_hubject_pcp_and_oem_confirmation": true,
		"pending_trugo_evse_pki_confirmation":      true,
		"iso15118_2_pnc_supported":                 true,
		"not_enrolled_in_hubject_pcp":              true,
		"v2g_root_not_trusted":                     true,
	}

	validTriState = map[string]bool{
		"yes":            true,
		"no":             true,
		"unknown":        true,
		"not_applicable": true,
	}

	validStatuses = map[string]bool{
		"pending":                  true,
		"assessed_public_baseline": true,
		"in_review":                true,
		"confirmed":                true,
	}

	validLabels = map[string]bool{
		"F": true,
		"K": true,
		"I": true,
		"U": true,
	}

	validPromiseModes = map[string]bool{
		"prohibited":        true,
		"conditional_on_k3": true,
	}
)

// Row represents one canonical TR-11 verification row.
type Row struct {
	Line               int
	CheckID            string
	QuestionTopic      string
	Subject            string
	Counterparty       string
	TechnicalFinding   string
	WMICode            string
	PCPEnrolled        string
	V2GRootTrusted     string
	VerificationStatus string
	EvidenceLabel      string
	EvidenceRef        string
	K3Feeds            string
	PilotPnCPromise    string
	Owner              string
	UpdatedDate        string
}

// ValidationResult summarizes TR-11 register & specification validation and Gate K3 readiness.
type ValidationResult struct {
	Rows                   []Row
	Errors                 []string
	K3ToggTrugoPnCReady    bool
	PilotPnCPromiseAllowed bool
}

// ValidateFiles loads and validates the TR-11 CSV register and optional companion Markdown spec.
func ValidateFiles(csvPath, specPath string) (*ValidationResult, error) {
	cf, err := os.Open(csvPath)
	if err != nil {
		return nil, fmt.Errorf("open tr-11 evidence csv %s: %w", csvPath, err)
	}
	defer cf.Close()

	var sf io.Reader
	if strings.TrimSpace(specPath) != "" {
		f, err := os.Open(specPath)
		if err != nil {
			return nil, fmt.Errorf("open tr-11 spec markdown %s: %w", specPath, err)
		}
		defer f.Close()
		sf = f
	}
	return Validate(cf, sf)
}

// Validate parses and validates the TR-11 CSV register and optional companion Markdown spec.
func Validate(csvReader io.Reader, specReader io.Reader) (*ValidationResult, error) {
	cr := csv.NewReader(csvReader)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1
	records, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse tr-11 csv: %w", err)
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("tr-11 csv must contain a header and at least one data row")
	}

	colIdx := make(map[string]int, len(records[0]))
	for i, col := range records[0] {
		colIdx[strings.ToLower(strings.TrimSpace(col))] = i
	}
	for _, req := range requiredColumns {
		if _, ok := colIdx[req]; !ok {
			return nil, fmt.Errorf("tr-11 csv missing required column %q", req)
		}
	}

	get := func(rec []string, col string) string {
		pos := colIdx[col]
		if pos >= len(rec) {
			return ""
		}
		return strings.TrimSpace(rec[pos])
	}

	res := &ValidationResult{}
	byCheck := make(map[string]Row, len(records)-1)

	for i, rec := range records[1:] {
		row := Row{
			Line:               i + 2,
			CheckID:            get(rec, "check_id"),
			QuestionTopic:      get(rec, "question_topic"),
			Subject:            get(rec, "subject"),
			Counterparty:       get(rec, "counterparty"),
			TechnicalFinding:   strings.ToLower(get(rec, "technical_finding")),
			WMICode:            get(rec, "wmi_code"),
			PCPEnrolled:        strings.ToLower(get(rec, "pcp_enrolled")),
			V2GRootTrusted:     strings.ToLower(get(rec, "v2g_root_trusted")),
			VerificationStatus: strings.ToLower(get(rec, "verification_status")),
			EvidenceLabel:      strings.ToUpper(get(rec, "evidence_label")),
			EvidenceRef:        get(rec, "evidence_ref"),
			K3Feeds:            strings.ToLower(get(rec, "k3_feeds")),
			PilotPnCPromise:    strings.ToLower(get(rec, "pilot_pnc_promise")),
			Owner:              get(rec, "owner"),
			UpdatedDate:        get(rec, "updated_date"),
		}
		res.Rows = append(res.Rows, row)

		prefix := row.CheckID
		if prefix == "" {
			prefix = fmt.Sprintf("line %d", row.Line)
		}
		if !knownChecks[row.CheckID] {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: unknown check_id %q", prefix, row.CheckID))
		}
		if prev, dup := byCheck[row.CheckID]; dup {
			res.Errors = append(res.Errors, fmt.Sprintf("duplicate check_id %q (lines %d and %d)", row.CheckID, prev.Line, row.Line))
		}
		byCheck[row.CheckID] = row

		if row.QuestionTopic == "" || row.Subject == "" || row.Counterparty == "" || row.Owner == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: question_topic, subject, counterparty, and owner must be non-empty", prefix))
		}
		if !validFindings[row.TechnicalFinding] {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid technical_finding %q", prefix, row.TechnicalFinding))
		}
		if !reWMI.MatchString(row.WMICode) || row.WMICode != ToggWMI {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: wmi_code must match ISO 3779 3-char WMI %q, got %q", prefix, ToggWMI, row.WMICode))
		}
		if !validTriState[row.PCPEnrolled] {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid pcp_enrolled %q", prefix, row.PCPEnrolled))
		}
		if !validTriState[row.V2GRootTrusted] {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid v2g_root_trusted %q", prefix, row.V2GRootTrusted))
		}
		if row.CheckID == CheckQ2ToggPCP && row.PCPEnrolled == "not_applicable" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: pcp_enrolled must be yes, no, or unknown for PCP check", prefix))
		}
		if row.CheckID == CheckQ3TrugoV2GRoot && row.V2GRootTrusted == "not_applicable" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: v2g_root_trusted must be yes, no, or unknown for V2G root check", prefix))
		}
		if !validStatuses[row.VerificationStatus] {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid verification_status %q", prefix, row.VerificationStatus))
		}
		if !validLabels[row.EvidenceLabel] {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid evidence_label %q", prefix, row.EvidenceLabel))
		}
		if row.K3Feeds != "yes" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: k3_feeds must be \"yes\" so TR-11 feeds Gate K3, got %q", prefix, row.K3Feeds))
		}
		if !validPromiseModes[row.PilotPnCPromise] {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid pilot_pnc_promise %q", prefix, row.PilotPnCPromise))
		}
		if !reDate.MatchString(row.UpdatedDate) {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid updated_date %q (expected YYYY-MM-DD)", prefix, row.UpdatedDate))
		}

		missingRef := row.EvidenceRef == "" || strings.EqualFold(row.EvidenceRef, "none")
		if row.EvidenceLabel == "F" && missingRef {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: evidence_label \"F\" requires non-empty evidence_ref", prefix))
		}
		if row.VerificationStatus == "confirmed" && row.EvidenceLabel != "F" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: confirmed verification_status requires evidence_label \"F\", got %q", prefix, row.EvidenceLabel))
		}

		joinedRow := strings.Join([]string{row.QuestionTopic, row.Subject, row.Counterparty, row.EvidenceRef, row.Owner}, " ")
		if reEmail.MatchString(joinedRow) || strings.Contains(strings.ToLower(joinedRow), "mailto:") {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: CSV fields must not leak personal e-mail addresses", prefix))
		}
	}

	for _, reqID := range requiredChecks {
		if _, ok := byCheck[reqID]; !ok {
			res.Errors = append(res.Errors, fmt.Sprintf("missing required check_id %q", reqID))
		}
	}

	q1, hasQ1 := byCheck[CheckQ1AutoCharge]
	q2, hasQ2 := byCheck[CheckQ2ToggPCP]
	q3, hasQ3 := byCheck[CheckQ3TrugoV2GRoot]

	allConfirmedPositive := hasQ1 && hasQ2 && hasQ3 &&
		q1.VerificationStatus == "confirmed" && q1.EvidenceLabel == "F" && q1.TechnicalFinding == "iso15118_2_pnc_supported" &&
		q2.VerificationStatus == "confirmed" && q2.EvidenceLabel == "F" && q2.TechnicalFinding == "iso15118_2_pnc_supported" && q2.PCPEnrolled == "yes" &&
		q3.VerificationStatus == "confirmed" && q3.EvidenceLabel == "F" && q3.TechnicalFinding == "iso15118_2_pnc_supported" && q3.V2GRootTrusted == "yes"

	for _, row := range res.Rows {
		if !allConfirmedPositive && row.PilotPnCPromise != "prohibited" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: pilot_pnc_promise must be \"prohibited\" unless all TR-11 checks are confirmed positive with F evidence (got %q)", row.CheckID, row.PilotPnCPromise))
		}
	}

	if specReader != nil {
		rawSpec, err := io.ReadAll(specReader)
		if err != nil {
			return nil, fmt.Errorf("read tr-11 spec markdown: %w", err)
		}
		specText := string(rawSpec)
		lowerSpec := strings.ToLower(specText)
		if reEmail.MatchString(specText) || strings.Contains(lowerSpec, "mailto:") {
			res.Errors = append(res.Errors, "spec markdown must not leak personal e-mail addresses")
		}
		for _, tok := range []string{
			"autocharge",
			"iso 15118",
			"nl1",
			"pcp",
			"v2g root",
			"k3",
			"no plug&charge promise",
		} {
			if !strings.Contains(lowerSpec, tok) {
				res.Errors = append(res.Errors, fmt.Sprintf("spec markdown missing required topic %q", tok))
			}
		}
	}

	if len(res.Errors) == 0 && allConfirmedPositive {
		res.K3ToggTrugoPnCReady = true
		res.PilotPnCPromiseAllowed = true
	}

	return res, nil
}

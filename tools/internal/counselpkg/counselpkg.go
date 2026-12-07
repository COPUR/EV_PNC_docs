// Package counselpkg validates the public-safe P0-04 (SEC-2) consolidated legal
// counsel package register (docs/compliance/p0-04-evidence.csv).
//
// It enforces completeness across all seven mandatory regulatory/contractual
// topics (Law 6493 + TR-01, TR-02, TR-04, TR-05, TR-06, TR-23), the single-
// package consolidation rule ("one package, not six emails"), zero-fabrication
// evidence invariants, and Gate K4 / full P0-04 readiness checks.
package counselpkg

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	// RequiredTopics lists the exact seven canonical topic IDs mandated by SEC-2 (P0-04).
	RequiredTopics = []string{
		"LAW-6493",
		"TR-01",
		"TR-02",
		"TR-04",
		"TR-05",
		"TR-06",
		"TR-23",
	}

	// GateK4Topics lists the topic IDs that block Gate K4 in go-no-go.md.
	GateK4Topics = []string{
		"TR-01",
		"TR-05",
		"TR-23",
	}

	expectedHeader = []string{
		"topic_id",
		"block_title",
		"target_cards",
		"gate_impact",
		"package_id",
		"dispatch_status",
		"answer_status",
		"evidence_label",
		"evidence_ref",
		"owner",
		"updated_date",
	}

	packageIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,64}$`)
)

// EvidenceRow represents one topic row in p0-04-evidence.csv.
type EvidenceRow struct {
	TopicID        string
	BlockTitle     string
	TargetCards    string
	GateImpact     string
	PackageID      string
	DispatchStatus string
	AnswerStatus   string
	EvidenceLabel  string
	EvidenceRef    string
	Owner          string
	UpdatedDate    string
}

// ValidationResult aggregates parsed rows, diagnostics, and gate readiness.
type ValidationResult struct {
	Rows            []EvidenceRow
	Errors          []string
	Warnings        []string
	SinglePackageID string
	AllDispatched   bool
	GateK4Ready     bool
	AllReady        bool
}

// ValidateEvidenceFile opens and validates a p0-04-evidence.csv file.
func ValidateEvidenceFile(path string) (*ValidationResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open evidence file: %w", err)
	}
	defer f.Close()
	return ValidateEvidence(f)
}

// ValidateEvidence parses and validates p0-04-evidence.csv content from r.
func ValidateEvidence(r io.Reader) (*ValidationResult, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = len(expectedHeader)

	header, err := cr.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("evidence CSV is empty")
		}
		return nil, fmt.Errorf("read header: %w", err)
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
	seen := make(map[string]EvidenceRow, len(RequiredTopics))
	packageIDs := make(map[string]struct{})

	lineNum := 1
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row %d: %w", lineNum+1, err)
		}
		lineNum++

		row := EvidenceRow{
			TopicID:        strings.TrimSpace(rec[0]),
			BlockTitle:     strings.TrimSpace(rec[1]),
			TargetCards:    strings.TrimSpace(rec[2]),
			GateImpact:     strings.TrimSpace(rec[3]),
			PackageID:      strings.TrimSpace(rec[4]),
			DispatchStatus: strings.TrimSpace(rec[5]),
			AnswerStatus:   strings.TrimSpace(rec[6]),
			EvidenceLabel:  strings.TrimSpace(rec[7]),
			EvidenceRef:    strings.TrimSpace(rec[8]),
			Owner:          strings.TrimSpace(rec[9]),
			UpdatedDate:    strings.TrimSpace(rec[10]),
		}
		res.Rows = append(res.Rows, row)

		prefix := fmt.Sprintf("row %d (%s)", lineNum, row.TopicID)

		if !slices.Contains(RequiredTopics, row.TopicID) {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: unknown topic_id %q", prefix, row.TopicID))
		} else if _, dup := seen[row.TopicID]; dup {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: duplicate topic_id %q", prefix, row.TopicID))
		} else {
			seen[row.TopicID] = row
		}

		if row.BlockTitle == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: block_title must not be empty", prefix))
		}
		if row.TargetCards == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: target_cards must not be empty", prefix))
		}
		if row.GateImpact == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: gate_impact must not be empty", prefix))
		}
		if row.Owner == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: owner must not be empty", prefix))
		} else if containsPrivateContact(row.Owner) {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: owner must not contain e-mail addresses in this public repository", prefix))
		}

		if containsPrivateContact(row.EvidenceRef) {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: evidence_ref must not contain e-mail addresses in this public repository", prefix))
		}

		if _, err := time.Parse("2006-01-02", row.UpdatedDate); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid updated_date %q (want YYYY-MM-DD)", prefix, row.UpdatedDate))
		}

		if row.DispatchStatus != "pending" && row.DispatchStatus != "dispatched" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid dispatch_status %q (want pending or dispatched)", prefix, row.DispatchStatus))
		}
		if row.AnswerStatus != "pending" && row.AnswerStatus != "answered" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid answer_status %q (want pending or answered)", prefix, row.AnswerStatus))
		}
		if row.EvidenceLabel != "F" && row.EvidenceLabel != "K" && row.EvidenceLabel != "I" && row.EvidenceLabel != "U" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid evidence_label %q (want F, K, I, or U)", prefix, row.EvidenceLabel))
		}

		hasRealRef := isRealEvidenceRef(row.EvidenceRef)

		if row.EvidenceLabel == "F" && !hasRealRef {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: evidence_label=F requires a non-empty evidence_ref (not placeholder)", prefix))
		}

		if row.DispatchStatus == "pending" && row.AnswerStatus == "pending" && row.EvidenceLabel == "F" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: pending row must not claim evidence_label=F before dispatch or answer", prefix))
		}

		if row.PackageID != "" {
			if !packageIDPattern.MatchString(row.PackageID) {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: invalid package_id %q (must match %s)", prefix, row.PackageID, packageIDPattern.String()))
			}
			packageIDs[row.PackageID] = struct{}{}
		}

		if row.DispatchStatus == "pending" && row.PackageID != "" {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: dispatch_status=pending must not set package_id %q", prefix, row.PackageID))
		}

		if row.DispatchStatus == "dispatched" {
			if row.PackageID == "" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: dispatch_status=dispatched requires a non-empty package_id", prefix))
			}
			if row.EvidenceLabel != "F" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: dispatch_status=dispatched requires evidence_label=F (got %q)", prefix, row.EvidenceLabel))
			}
			if !hasRealRef && row.EvidenceLabel != "F" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: dispatch_status=dispatched requires a non-empty evidence_ref (not placeholder)", prefix))
			}
		}

		if row.AnswerStatus == "answered" {
			if row.DispatchStatus != "dispatched" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: answer_status=answered requires dispatch_status=dispatched", prefix))
			}
			if row.EvidenceLabel != "F" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: answer_status=answered requires evidence_label=F (got %q)", prefix, row.EvidenceLabel))
			}
			if !hasRealRef && row.EvidenceLabel != "F" {
				res.Errors = append(res.Errors, fmt.Sprintf("%s: answer_status=answered requires a non-empty evidence_ref (not placeholder)", prefix))
			}
		}
	}

	dispatchedRequired := 0
	answeredRequired := 0
	for _, req := range RequiredTopics {
		row, ok := seen[req]
		if !ok {
			res.Errors = append(res.Errors, fmt.Sprintf("missing required topic_id %q", req))
			continue
		}
		if row.DispatchStatus == "dispatched" {
			dispatchedRequired++
		}
		if row.AnswerStatus == "answered" {
			answeredRequired++
		}
	}

	if len(packageIDs) > 1 {
		ids := make([]string, 0, len(packageIDs))
		for id := range packageIDs {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		res.Errors = append(res.Errors, fmt.Sprintf("single-package violation: all dispatched topics must share one package_id, found %v", ids))
	}

	if dispatchedRequired > 0 && dispatchedRequired < len(RequiredTopics) {
		res.Warnings = append(res.Warnings, fmt.Sprintf("partial dispatch: %d of %d required topics marked dispatched (SEC-2 requires one consolidated package)", dispatchedRequired, len(RequiredTopics)))
	}

	if len(res.Errors) == 0 && dispatchedRequired == len(RequiredTopics) && len(packageIDs) == 1 {
		for id := range packageIDs {
			res.SinglePackageID = id
		}
		res.AllDispatched = true

		k4OK := true
		for _, id := range GateK4Topics {
			row := seen[id]
			if row.AnswerStatus != "answered" || row.EvidenceLabel != "F" {
				k4OK = false
				break
			}
		}
		res.GateK4Ready = k4OK
		res.AllReady = answeredRequired == len(RequiredTopics)
	}

	return res, nil
}

func isRealEvidenceRef(ref string) bool {
	s := strings.ToLower(strings.TrimSpace(ref))
	switch s {
	case "", "none", "n/a", "na", "tbd", "-", "pending", "null":
		return false
	default:
		return true
	}
}

func containsPrivateContact(s string) bool {
	lower := strings.ToLower(s)
	return strings.Contains(lower, "@") || strings.Contains(lower, "mailto:")
}

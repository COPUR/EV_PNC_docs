package counselpkg

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRealEvidenceFileValidAndPending(t *testing.T) {
	path := filepath.Join("..", "..", "..", "docs", "compliance", "p0-04-evidence.csv")
	res, err := ValidateEvidenceFile(path)
	if err != nil {
		t.Fatalf("ValidateEvidenceFile(%s) failed: %v", path, err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("unexpected validation errors: %v", res.Errors)
	}
	if len(res.Warnings) > 0 {
		t.Fatalf("unexpected validation warnings: %v", res.Warnings)
	}
	if len(res.Rows) != len(RequiredTopics) {
		t.Fatalf("got %d rows, want %d", len(res.Rows), len(RequiredTopics))
	}
	if res.AllDispatched || res.GateK4Ready || res.AllReady {
		t.Fatalf("expected pending state before PO dispatch/answers, got %+v", res)
	}
}

func TestSinglePackageDispatchedAndGateK4Ready(t *testing.T) {
	csvData := strings.Join([]string{
		"topic_id,block_title,target_cards,gate_impact,package_id,dispatch_status,answer_status,evidence_label,evidence_ref,owner,updated_date",
		"LAW-6493,Law 6493,P0-05;SEC-15,Payments ADR,PKG-2026-12-05,dispatched,pending,F,PO-MAIL-001,PO + Counsel,2026-12-05",
		"TR-01,EPDK resale,SEC-6,K4,PKG-2026-12-05,dispatched,answered,F,PO-OPINION-TR01,PO + Counsel,2026-12-06",
		"TR-02,EPDK 30-day,SEC-7,Roaming,PKG-2026-12-05,dispatched,pending,F,PO-MAIL-001,PO + Counsel,2026-12-05",
		"TR-04,TR entity EUR tax,SEC-9,K7,PKG-2026-12-05,dispatched,pending,F,PO-MAIL-001,PO + Counsel,2026-12-05",
		"TR-05,KVKK Art 9,SEC-10;SEC-12,K4,PKG-2026-12-05,dispatched,answered,F,PO-OPINION-TR05,PO + Counsel,2026-12-06",
		"TR-06,B2C TL/kWh rule,DEC-13,K8,PKG-2026-12-05,dispatched,pending,F,PO-MAIL-001,PO + Counsel,2026-12-05",
		"TR-23,Hub contracts,SEC-11;SEC-17,K4,PKG-2026-12-05,dispatched,answered,F,PO-OPINION-TR23,PO + Counsel,2026-12-06",
	}, "\n")

	res, err := ValidateEvidence(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("ValidateEvidence failed: %v", err)
	}
	if len(res.Errors) > 0 || len(res.Warnings) > 0 {
		t.Fatalf("unexpected diagnostics: errors=%v warnings=%v", res.Errors, res.Warnings)
	}
	if !res.AllDispatched || res.SinglePackageID != "PKG-2026-12-05" {
		t.Fatalf("expected all dispatched under PKG-2026-12-05, got %+v", res)
	}
	if !res.GateK4Ready {
		t.Fatalf("expected GateK4Ready=true when TR-01, TR-05, TR-23 are answered")
	}
	if res.AllReady {
		t.Fatalf("expected AllReady=false while LAW-6493/TR-02/TR-04/TR-06 are pending")
	}
}

func TestAllSevenTopicsAnsweredSetsAllReady(t *testing.T) {
	csvData := strings.Join([]string{
		"topic_id,block_title,target_cards,gate_impact,package_id,dispatch_status,answer_status,evidence_label,evidence_ref,owner,updated_date",
		"LAW-6493,Law 6493,P0-05;SEC-15,Payments ADR,PKG-01,dispatched,answered,F,OP-1,PO + Counsel,2026-12-06",
		"TR-01,EPDK resale,SEC-6,K4,PKG-01,dispatched,answered,F,OP-2,PO + Counsel,2026-12-06",
		"TR-02,EPDK 30-day,SEC-7,Roaming,PKG-01,dispatched,answered,F,OP-3,PO + Counsel,2026-12-06",
		"TR-04,TR entity EUR tax,SEC-9,K7,PKG-01,dispatched,answered,F,OP-4,PO + Counsel,2026-12-06",
		"TR-05,KVKK Art 9,SEC-10;SEC-12,K4,PKG-01,dispatched,answered,F,OP-5,PO + Counsel,2026-12-06",
		"TR-06,B2C TL/kWh rule,DEC-13,K8,PKG-01,dispatched,answered,F,OP-6,PO + Counsel,2026-12-06",
		"TR-23,Hub contracts,SEC-11;SEC-17,K4,PKG-01,dispatched,answered,F,OP-7,PO + Counsel,2026-12-06",
	}, "\n")

	res, err := ValidateEvidence(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("ValidateEvidence failed: %v", err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("unexpected errors: %v", res.Errors)
	}
	if !res.GateK4Ready || !res.AllReady {
		t.Fatalf("expected GateK4Ready=true and AllReady=true, got %+v", res)
	}
}

func TestRejectsMultiplePackageIDs(t *testing.T) {
	csvData := strings.Join([]string{
		"topic_id,block_title,target_cards,gate_impact,package_id,dispatch_status,answer_status,evidence_label,evidence_ref,owner,updated_date",
		"LAW-6493,Law 6493,P0-05,Payments ADR,PKG-EMAIL-1,dispatched,pending,F,REF-1,PO,2026-12-05",
		"TR-01,EPDK resale,SEC-6,K4,PKG-EMAIL-2,dispatched,pending,F,REF-2,PO,2026-12-05",
		"TR-02,EPDK 30-day,SEC-7,Roaming,PKG-EMAIL-2,dispatched,pending,F,REF-2,PO,2026-12-05",
		"TR-04,TR entity EUR tax,SEC-9,K7,PKG-EMAIL-2,dispatched,pending,F,REF-2,PO,2026-12-05",
		"TR-05,KVKK Art 9,SEC-10,K4,PKG-EMAIL-2,dispatched,pending,F,REF-2,PO,2026-12-05",
		"TR-06,B2C TL/kWh rule,DEC-13,K8,PKG-EMAIL-2,dispatched,pending,F,REF-2,PO,2026-12-05",
		"TR-23,Hub contracts,SEC-11,K4,PKG-EMAIL-2,dispatched,pending,F,REF-2,PO,2026-12-05",
	}, "\n")

	res, err := ValidateEvidence(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("ValidateEvidence failed: %v", err)
	}
	if !containsSubstring(res.Errors, "single-package violation") {
		t.Fatalf("expected single-package violation error, got %v", res.Errors)
	}
	if res.AllDispatched || res.GateK4Ready {
		t.Fatalf("expected readiness flags false on single-package violation")
	}
}

func TestRejectsFabricatedAndMissingRows(t *testing.T) {
	csvData := strings.Join([]string{
		"topic_id,block_title,target_cards,gate_impact,package_id,dispatch_status,answer_status,evidence_label,evidence_ref,owner,updated_date",
		"LAW-6493,Law 6493,P0-05,Payments ADR,,pending,answered,U,none,PO,2026-12-05",
		"TR-01,EPDK resale,SEC-6,K4,PKG-1,pending,pending,F,none,PO,not-a-date",
		"TR-99,Unknown,SEC-99,None,,pending,pending,U,none,PO,2026-12-05",
	}, "\n")

	res, err := ValidateEvidence(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("ValidateEvidence failed: %v", err)
	}
	for _, want := range []string{
		"answer_status=answered requires dispatch_status=dispatched",
		"dispatch_status=pending must not set package_id",
		"evidence_label=F requires a non-empty evidence_ref",
		"invalid updated_date",
		"unknown topic_id",
		`missing required topic_id "TR-05"`,
	} {
		if !containsSubstring(res.Errors, want) {
			t.Errorf("expected error containing %q, got %v", want, res.Errors)
		}
	}
}

func TestWarnsOnPartialDispatch(t *testing.T) {
	csvData := strings.Join([]string{
		"topic_id,block_title,target_cards,gate_impact,package_id,dispatch_status,answer_status,evidence_label,evidence_ref,owner,updated_date",
		"LAW-6493,Law 6493,P0-05,Payments ADR,PKG-1,dispatched,pending,F,REF-1,PO,2026-12-05",
		"TR-01,EPDK resale,SEC-6,K4,,pending,pending,U,none,PO,2026-12-05",
		"TR-02,EPDK 30-day,SEC-7,Roaming,,pending,pending,U,none,PO,2026-12-05",
		"TR-04,TR entity EUR tax,SEC-9,K7,,pending,pending,U,none,PO,2026-12-05",
		"TR-05,KVKK Art 9,SEC-10,K4,,pending,pending,U,none,PO,2026-12-05",
		"TR-06,B2C TL/kWh rule,DEC-13,K8,,pending,pending,U,none,PO,2026-12-05",
		"TR-23,Hub contracts,SEC-11,K4,,pending,pending,U,none,PO,2026-12-05",
	}, "\n")

	res, err := ValidateEvidence(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("ValidateEvidence failed: %v", err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("unexpected errors: %v", res.Errors)
	}
	if !containsSubstring(res.Warnings, "partial dispatch") {
		t.Fatalf("expected partial dispatch warning, got %v", res.Warnings)
	}
}

func TestRejectsPendingWithFactLabelAndPlaceholderRefs(t *testing.T) {
	csvData := strings.Join([]string{
		"topic_id,block_title,target_cards,gate_impact,package_id,dispatch_status,answer_status,evidence_label,evidence_ref,owner,updated_date",
		"LAW-6493,Law 6493,PLT-12;SEC-15,Payments ADR,,pending,pending,F,PO-REF-01,PO + Counsel,2026-12-07",
		"TR-01,EPDK resale,SEC-6,K4,PKG-01,dispatched,pending,F,TBD,PO + Counsel,2026-12-07",
		"TR-02,EPDK 30-day,SEC-7,Roaming,PKG-01,dispatched,pending,F,N/A,PO + Counsel,2026-12-07",
		"TR-04,TR entity EUR tax,SEC-9,K7,PKG-01,dispatched,pending,F,-,PO + Counsel,2026-12-07",
		"TR-05,KVKK Art 9,SEC-10;SEC-12,K4,,pending,pending,U,none,PO + Counsel,2026-12-07",
		"TR-06,B2C TL/kWh rule,DEC-13,K8,,pending,pending,U,none,PO + Counsel,2026-12-07",
		"TR-23,Hub contracts,SEC-11;SEC-17,K4,,pending,pending,U,none,PO + Counsel,2026-12-07",
	}, "\n")

	res, err := ValidateEvidence(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("ValidateEvidence failed: %v", err)
	}
	for _, want := range []string{
		"pending row must not claim evidence_label=F",
		"row 3 (TR-01): evidence_label=F requires a non-empty evidence_ref",
		"row 4 (TR-02): evidence_label=F requires a non-empty evidence_ref",
		"row 5 (TR-04): evidence_label=F requires a non-empty evidence_ref",
	} {
		if !containsSubstring(res.Errors, want) {
			t.Errorf("expected error containing %q, got %v", want, res.Errors)
		}
	}
}

func TestRejectsEmailAddressInPublicEvidenceRegister(t *testing.T) {
	csvData := strings.Join([]string{
		"topic_id,block_title,target_cards,gate_impact,package_id,dispatch_status,answer_status,evidence_label,evidence_ref,owner,updated_date",
		"LAW-6493,Law 6493,PLT-12;SEC-15,Payments ADR,PKG-01,dispatched,pending,F,mailto:counsel@example.invalid,PO + Counsel,2026-12-07",
		"TR-01,EPDK resale,SEC-6,K4,,pending,pending,U,none,counsel@example.invalid,2026-12-07",
		"TR-02,EPDK 30-day,SEC-7,Roaming,,pending,pending,U,none,PO + Counsel,2026-12-07",
		"TR-04,TR entity EUR tax,SEC-9,K7,,pending,pending,U,none,PO + Counsel,2026-12-07",
		"TR-05,KVKK Art 9,SEC-10;SEC-12,K4,,pending,pending,U,none,PO + Counsel,2026-12-07",
		"TR-06,B2C TL/kWh rule,DEC-13,K8,,pending,pending,U,none,PO + Counsel,2026-12-07",
		"TR-23,Hub contracts,SEC-11;SEC-17,K4,,pending,pending,U,none,PO + Counsel,2026-12-07",
	}, "\n")

	res, err := ValidateEvidence(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("ValidateEvidence failed: %v", err)
	}
	for _, want := range []string{
		"evidence_ref must not contain e-mail addresses",
		"owner must not contain e-mail addresses",
	} {
		if !containsSubstring(res.Errors, want) {
			t.Errorf("expected error containing %q, got %v", want, res.Errors)
		}
	}
}

func TestPartialDispatchCountIgnoresUnknownTopics(t *testing.T) {
	csvData := strings.Join([]string{
		"topic_id,block_title,target_cards,gate_impact,package_id,dispatch_status,answer_status,evidence_label,evidence_ref,owner,updated_date",
		"LAW-6493,Law 6493,PLT-12,Payments ADR,PKG-01,dispatched,pending,F,REF-1,PO,2026-12-07",
		"TR-01,EPDK resale,SEC-6,K4,PKG-01,dispatched,pending,F,REF-1,PO,2026-12-07",
		"TR-02,EPDK 30-day,SEC-7,Roaming,PKG-01,dispatched,pending,F,REF-1,PO,2026-12-07",
		"TR-04,TR entity EUR tax,SEC-9,K7,PKG-01,dispatched,pending,F,REF-1,PO,2026-12-07",
		"TR-05,KVKK Art 9,SEC-10,K4,PKG-01,dispatched,pending,F,REF-1,PO,2026-12-07",
		"TR-06,B2C TL/kWh rule,DEC-13,K8,PKG-01,dispatched,pending,F,REF-1,PO,2026-12-07",
		"TR-99,Unknown extra,SEC-99,None,PKG-01,dispatched,pending,F,REF-1,PO,2026-12-07",
	}, "\n")

	res, err := ValidateEvidence(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("ValidateEvidence failed: %v", err)
	}
	if !containsSubstring(res.Errors, `unknown topic_id "TR-99"`) {
		t.Errorf("expected unknown topic error, got %v", res.Errors)
	}
	if !containsSubstring(res.Errors, `missing required topic_id "TR-23"`) {
		t.Errorf("expected missing TR-23 error, got %v", res.Errors)
	}
	if !containsSubstring(res.Warnings, "partial dispatch: 6 of 7 required topics") {
		t.Errorf("expected partial dispatch warning for 6 of 7 required topics, got %v", res.Warnings)
	}
	if res.AllDispatched {
		t.Fatalf("expected AllDispatched=false when TR-23 is missing")
	}
}

func TestAcceptsUTF8BOMHeader(t *testing.T) {
	csvData := "\uFEFF" + strings.Join([]string{
		"topic_id,block_title,target_cards,gate_impact,package_id,dispatch_status,answer_status,evidence_label,evidence_ref,owner,updated_date",
		"LAW-6493,Law 6493,PLT-12,Payments ADR,,pending,pending,U,none,PO,2026-12-07",
		"TR-01,EPDK resale,SEC-6,K4,,pending,pending,U,none,PO,2026-12-07",
		"TR-02,EPDK 30-day,SEC-7,Roaming,,pending,pending,U,none,PO,2026-12-07",
		"TR-04,TR entity EUR tax,SEC-9,K7,,pending,pending,U,none,PO,2026-12-07",
		"TR-05,KVKK Art 9,SEC-10,K4,,pending,pending,U,none,PO,2026-12-07",
		"TR-06,B2C TL/kWh rule,DEC-13,K8,,pending,pending,U,none,PO,2026-12-07",
		"TR-23,Hub contracts,SEC-11,K4,,pending,pending,U,none,PO,2026-12-07",
	}, "\n")

	res, err := ValidateEvidence(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("expected UTF-8 BOM header to parse cleanly, got: %v", err)
	}
	if len(res.Errors) > 0 || len(res.Warnings) > 0 {
		t.Fatalf("unexpected diagnostics: errors=%v warnings=%v", res.Errors, res.Warnings)
	}
}

func containsSubstring(items []string, sub string) bool {
	for _, s := range items {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

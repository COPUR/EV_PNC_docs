package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIStrictOnRealEvidenceFile(t *testing.T) {
	path := filepath.Join("..", "..", "..", "docs", "compliance", "p0-04-evidence.csv")
	var stdout, stderr bytes.Buffer

	code := run([]string{path, "--strict"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "7 topics, 0 warnings, 0 errors, gate_k4=PENDING, all_p0_04=PENDING") {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}
}

func TestCLIRequireK4FailsWhilePending(t *testing.T) {
	path := filepath.Join("..", "..", "..", "docs", "compliance", "p0-04-evidence.csv")
	var stdout, stderr bytes.Buffer

	code := run([]string{path, "--require-k4"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1 with --require-k4 while pending, got %d", code)
	}
}

func TestCLIRequireK4AndAllSucceedWhenAnswered(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "evidence.csv")
	data := strings.Join([]string{
		"topic_id,block_title,target_cards,gate_impact,package_id,dispatch_status,answer_status,evidence_label,evidence_ref,owner,updated_date",
		"LAW-6493,Law 6493,P0-05;SEC-15,Payments ADR,PKG-01,dispatched,answered,F,OP-1,PO + Counsel,2026-12-06",
		"TR-01,EPDK resale,SEC-6,K4,PKG-01,dispatched,answered,F,OP-2,PO + Counsel,2026-12-06",
		"TR-02,EPDK 30-day,SEC-7,Roaming,PKG-01,dispatched,answered,F,OP-3,PO + Counsel,2026-12-06",
		"TR-04,TR entity EUR tax,SEC-9,K7,PKG-01,dispatched,answered,F,OP-4,PO + Counsel,2026-12-06",
		"TR-05,KVKK Art 9,SEC-10;SEC-12,K4,PKG-01,dispatched,answered,F,OP-5,PO + Counsel,2026-12-06",
		"TR-06,B2C TL/kWh rule,DEC-13,K8,PKG-01,dispatched,answered,F,OP-6,PO + Counsel,2026-12-06",
		"TR-23,Hub contracts,SEC-11;SEC-17,K4,PKG-01,dispatched,answered,F,OP-7,PO + Counsel,2026-12-06",
	}, "\n")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write temp csv: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{path, "--strict", "--require-k4", "--require-all"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "gate_k4=READY (PKG-01), all_p0_04=READY (PKG-01)") {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}
}

func TestCLIUsageErrorOnMissingArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("expected exit 2 on missing args, got %d", code)
	}
}

func TestCLIStrictFailsOnPartialDispatchAndSupportsEndOfFlags(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "-evidence.csv")
	data := strings.Join([]string{
		"topic_id,block_title,target_cards,gate_impact,package_id,dispatch_status,answer_status,evidence_label,evidence_ref,owner,updated_date",
		"LAW-6493,Law 6493,PLT-12,Payments ADR,PKG-01,dispatched,pending,F,REF-1,PO,2026-12-07",
		"TR-01,EPDK resale,SEC-6,K4,,pending,pending,U,none,PO,2026-12-07",
		"TR-02,EPDK 30-day,SEC-7,Roaming,,pending,pending,U,none,PO,2026-12-07",
		"TR-04,TR entity EUR tax,SEC-9,K7,,pending,pending,U,none,PO,2026-12-07",
		"TR-05,KVKK Art 9,SEC-10,K4,,pending,pending,U,none,PO,2026-12-07",
		"TR-06,B2C TL/kWh rule,DEC-13,K8,,pending,pending,U,none,PO,2026-12-07",
		"TR-23,Hub contracts,SEC-11,K4,,pending,pending,U,none,PO,2026-12-07",
	}, "\n")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write temp csv: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"--strict", "--", path}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit 1 on partial dispatch with --strict, got %d (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "WARN: partial dispatch:") {
		t.Fatalf("expected partial dispatch warning on stderr, got %q", stderr.String())
	}
}

func TestCLIRequireAllFailsWhenOnlyK4Answered(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "k4-only.csv")
	data := strings.Join([]string{
		"topic_id,block_title,target_cards,gate_impact,package_id,dispatch_status,answer_status,evidence_label,evidence_ref,owner,updated_date",
		"LAW-6493,Law 6493,PLT-12,Payments ADR,PKG-01,dispatched,pending,F,REF-1,PO,2026-12-07",
		"TR-01,EPDK resale,SEC-6,K4,PKG-01,dispatched,answered,F,OP-1,PO,2026-12-07",
		"TR-02,EPDK 30-day,SEC-7,Roaming,PKG-01,dispatched,pending,F,REF-1,PO,2026-12-07",
		"TR-04,TR entity EUR tax,SEC-9,K7,PKG-01,dispatched,pending,F,REF-1,PO,2026-12-07",
		"TR-05,KVKK Art 9,SEC-10,K4,PKG-01,dispatched,answered,F,OP-2,PO,2026-12-07",
		"TR-06,B2C TL/kWh rule,DEC-13,K8,PKG-01,dispatched,pending,F,REF-1,PO,2026-12-07",
		"TR-23,Hub contracts,SEC-11,K4,PKG-01,dispatched,answered,F,OP-3,PO,2026-12-07",
	}, "\n")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write temp csv: %v", err)
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{path, "--strict", "--require-k4"}, &stdout, &stderr); code != 0 {
		t.Fatalf("expected exit 0 with --require-k4, got %d (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{path, "--strict", "--require-all"}, &stdout, &stderr); code != 1 {
		t.Fatalf("expected exit 1 with --require-all when only K4 topics answered, got %d (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
	}
}

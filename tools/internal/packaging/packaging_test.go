package packaging

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRealComponentsV2_1(t *testing.T) {
	path := filepath.Join("..", "..", "..", "docs", "architecture", "kafka-backend", "tools", "components_v2_1.csv")
	res, err := CheckFile(path)
	if err != nil {
		t.Fatalf("CheckFile(%s): %v", path, err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("unexpected packaging errors: %v", res.Errors)
	}
	if len(res.Warnings) > 0 {
		t.Fatalf("unexpected strict packaging warnings: %v", res.Warnings)
	}
}

func TestDetectsADPCycle(t *testing.T) {
	res := CheckRows([]ComponentRow{
		{Component: "a", Repo: "r1", Kind: "svc", Abstractness: 0.5, DependsOn: []string{"b"}},
		{Component: "b", Repo: "r2", Kind: "svc", Abstractness: 0.5, DependsOn: []string{"a"}},
	})
	if len(res.Cycles) != 1 {
		t.Fatalf("expected 1 cycle, got %v", res.Cycles)
	}
	if len(res.Errors) == 0 || !strings.Contains(res.Errors[0], "ADP") {
		t.Fatalf("expected ADP error, got %v", res.Errors)
	}
}

func TestDetectsSDPViolationAndMainSequenceDistance(t *testing.T) {
	res2 := CheckRows([]ComponentRow{
		{Component: "c1", Repo: "r", Kind: "d", Abstractness: 0.0, DependsOn: nil},
		{Component: "c2", Repo: "r", Kind: "d", Abstractness: 0.0, DependsOn: nil},
		{Component: "caller-stable", Repo: "r", Kind: "api", Abstractness: 0.8, DependsOn: []string{"callee-unstable"}},
		{Component: "u1", Repo: "r", Kind: "d", Abstractness: 0.0, DependsOn: []string{"caller-stable"}},
		{Component: "u2", Repo: "r", Kind: "d", Abstractness: 0.0, DependsOn: []string{"caller-stable"}},
		{Component: "callee-unstable", Repo: "r", Kind: "impl", Abstractness: 0.0, DependsOn: []string{"c1", "c2"}},
	})
	// caller-stable: Ca=2, Ce=1 => I=0.33; callee-unstable: Ca=1, Ce=2 => I=0.67 => SDP violation!
	if len(res2.SDPViolations) != 1 {
		t.Fatalf("expected 1 SDP violation, got %v", res2.SDPViolations)
	}
}

func TestCheckFileReaderAndRowEdgeCases(t *testing.T) {
	if _, err := CheckFile(filepath.Join(t.TempDir(), "missing.csv")); err == nil {
		t.Fatalf("expected error for missing file")
	}

	if _, err := CheckReader(strings.NewReader("\"unclosed")); err == nil {
		t.Fatalf("expected csv parse error")
	}

	emptyRes, err := CheckReader(strings.NewReader("component,repo,kind,abstractness,depends_on\n"))
	if err != nil {
		t.Fatalf("unexpected error for header-only csv: %v", err)
	}
	if len(emptyRes.Errors) == 0 {
		t.Fatalf("expected error for empty data rows")
	}

	if _, err := CheckReader(strings.NewReader("component,repo\na,r\n")); err == nil {
		t.Fatalf("expected missing required column error")
	}

	if _, err := CheckReader(strings.NewReader("component,repo,kind,abstractness,depends_on\na,r,lib,not-a-float,-\n")); err == nil {
		t.Fatalf("expected invalid abstractness error")
	}

	// Duplicate dependency and unknown dependency handling.
	res := CheckRows([]ComponentRow{
		{Component: "core", Repo: "r1", Kind: "lib", Abstractness: 1.0, DependsOn: nil},
		{Component: "svc", Repo: "r2", Kind: "svc", Abstractness: 0.0, DependsOn: []string{"core", "core", "ghost"}},
	})
	if len(res.Errors) != 1 || !strings.Contains(res.Errors[0], "unknown dependency") {
		t.Fatalf("expected single unknown dependency error, got %v", res.Errors)
	}
}

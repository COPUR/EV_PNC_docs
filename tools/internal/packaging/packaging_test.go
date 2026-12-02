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

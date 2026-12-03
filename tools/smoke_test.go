package tools_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	return abs
}

func buildAndRunCLI(t *testing.T, pkg string, args ...string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), filepath.Base(pkg))

	buildCmd := exec.Command("go", "build", "-o", bin, pkg)
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build %s failed: %v\n%s", pkg, err, string(out))
	}

	runCmd := exec.Command(bin, args...)
	out, err := runCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v failed: %v\n%s", pkg, args, err, string(out))
	}
	return string(out)
}

func assertNonEmptyFile(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("expected file %s: %v", path, err)
	}
	if info.IsDir() {
		t.Fatalf("expected regular file at %s, got directory", path)
	}
	if info.Size() == 0 {
		t.Fatalf("expected non-empty file at %s", path)
	}
}

// TestWalkingSkeletonSmoke verifies the EV_PNC_docs repository end-to-end:
// both Go validator CLIs build and pass strict validation against the live catalogues,
// mkdocs navigation targets and architecture diagrams exist, README documents
// ownership/run/test steps, and required CI workflow definitions are present.
func TestWalkingSkeletonSmoke(t *testing.T) {
	root := repoRoot(t)

	t.Run("EventflowCheckCLI", func(t *testing.T) {
		topicsCSV := filepath.Join(root, "docs", "architecture", "kafka-backend", "tools", "topics.csv")
		out := buildAndRunCLI(t, "./cmd/eventflow-check", topicsCSV, "--strict")
		if !strings.Contains(out, "eventflow-check:") || !strings.Contains(out, "0 warnings, 0 errors") {
			t.Fatalf("unexpected eventflow-check output:\n%s", out)
		}
	})

	t.Run("PackagingCheckCLI", func(t *testing.T) {
		componentsCSV := filepath.Join(root, "docs", "architecture", "kafka-backend", "tools", "components_v2_1.csv")
		out := buildAndRunCLI(t, "./cmd/packaging-check", componentsCSV, "--strict")
		if !strings.Contains(out, "hub-contracts") || !strings.Contains(out, "ocpi-model") {
			t.Fatalf("unexpected packaging-check output:\n%s", out)
		}
	})

	t.Run("MkDocsNavTargetsExist", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join(root, "mkdocs.yml"))
		if err != nil {
			t.Fatalf("read mkdocs.yml: %v", err)
		}
		navEntryRe := regexp.MustCompile(`:\s+([A-Za-z0-9_./-]+\.md)\s*$`)
		var count int
		for _, line := range strings.Split(string(raw), "\n") {
			m := navEntryRe.FindStringSubmatch(line)
			if len(m) != 2 {
				continue
			}
			count++
			assertNonEmptyFile(t, filepath.Join(root, "docs", filepath.FromSlash(m[1])))
		}
		if count < 10 {
			t.Fatalf("expected at least 10 mkdocs nav markdown targets, found %d", count)
		}
	})

	t.Run("ArchitectureDiagramsExist", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join(root, "README.md"))
		if err != nil {
			t.Fatalf("read README.md: %v", err)
		}
		diagramRe := regexp.MustCompile(`docs/architecture/diagrams/[A-Za-z0-9_.-]+\.(?:svg|puml)`)
		matches := diagramRe.FindAllString(string(raw), -1)
		if len(matches) < 6 {
			t.Fatalf("expected at least 6 diagram references in README.md, found %d", len(matches))
		}
		for _, rel := range matches {
			assertNonEmptyFile(t, filepath.Join(root, filepath.FromSlash(rel)))
		}
	})

	t.Run("ReadmeWalkingSkeletonSections", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join(root, "README.md"))
		if err != nil {
			t.Fatalf("read README.md: %v", err)
		}
		content := string(raw)
		required := []string{
			"PLT Platform",
			"## How to run",
			"## How to test",
			"docs/ci-gates.md",
		}
		for _, token := range required {
			if !strings.Contains(content, token) {
				t.Errorf("README.md missing required walking-skeleton token %q", token)
			}
		}
	})

	t.Run("CIWorkflowsPresent", func(t *testing.T) {
		workflows := []string{
			".github/workflows/docs.yml",
			".github/workflows/auditor.yml",
			".github/workflows/review.yml",
		}
		for _, rel := range workflows {
			assertNonEmptyFile(t, filepath.Join(root, filepath.FromSlash(rel)))
		}
	})
}

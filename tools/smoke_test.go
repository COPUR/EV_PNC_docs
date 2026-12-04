package tools_test

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

const cliCommandTimeout = 60 * time.Second

var (
	mkdocsNavEntryRe = regexp.MustCompile(`:\s+([A-Za-z0-9_./-]+\.md)\s*$`)
	readmeDiagramRe  = regexp.MustCompile(`docs/architecture/diagrams/[A-Za-z0-9_.-]+\.(?:svg|puml)`)
)

func repoRoot(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	return abs
}

func buildCLI(t *testing.T, pkg string) string {
	t.Helper()
	name := filepath.Base(pkg)
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)

	ctx, cancel := context.WithTimeout(context.Background(), cliCommandTimeout)
	defer cancel()

	buildCmd := exec.CommandContext(ctx, "go", "build", "-o", bin, pkg)
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build %s failed: %v\n%s", pkg, err, string(out))
	}
	return bin
}

func runCLI(t *testing.T, bin string, args ...string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), cliCommandTimeout)
	defer cancel()

	out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
	return string(out), err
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

func writeTempFixture(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write fixture %s: %v", name, err)
	}
	return path
}

// TestWalkingSkeletonSmoke verifies the EV_PNC_docs repository end-to-end:
// both Go validator CLIs build, pass strict validation against the live catalogues,
// reject invalid fixtures fail-closed, mkdocs navigation targets and architecture
// diagrams exist, README documents ownership/run/test steps, and required CI
// workflow gates are configured.
func TestWalkingSkeletonSmoke(t *testing.T) {
	root := repoRoot(t)

	t.Run("EventflowCheckCLI", func(t *testing.T) {
		bin := buildCLI(t, "./cmd/eventflow-check")

		topicsCSV := filepath.Join(root, "docs", "architecture", "kafka-backend", "tools", "topics.csv")
		out, err := runCLI(t, bin, topicsCSV, "--strict")
		if err != nil {
			t.Fatalf("eventflow-check failed on live topics.csv: %v\n%s", err, out)
		}
		if !strings.Contains(out, "eventflow-check:") || !strings.Contains(out, "0 warnings, 0 errors") {
			t.Fatalf("unexpected eventflow-check output:\n%s", out)
		}

		invalidCSV := writeTempFixture(t, "invalid_topics.csv",
			"topic,owner,key,partitions,cleanup,retention,class,data_class,consumers,note\n"+
				"ev.bad.topic.v1,unknown-svc,,0,delete,,B-state,public,ghost,broken\n",
		)
		badOut, badErr := runCLI(t, bin, invalidCSV, "--strict")
		if badErr == nil {
			t.Fatalf("expected eventflow-check to reject invalid CSV, got exit 0:\n%s", badOut)
		}
		if !strings.Contains(badOut, "ERROR:") {
			t.Fatalf("expected ERROR diagnostic on invalid topics CSV, got:\n%s", badOut)
		}
	})

	t.Run("PackagingCheckCLI", func(t *testing.T) {
		bin := buildCLI(t, "./cmd/packaging-check")

		componentsCSV := filepath.Join(root, "docs", "architecture", "kafka-backend", "tools", "components_v2_1.csv")
		out, err := runCLI(t, bin, componentsCSV, "--strict")
		if err != nil {
			t.Fatalf("packaging-check failed on live components_v2_1.csv: %v\n%s", err, out)
		}
		if !strings.Contains(out, "hub-contracts") || !strings.Contains(out, "ocpi-model") {
			t.Fatalf("unexpected packaging-check output:\n%s", out)
		}
		if strings.Contains(out, "ERROR:") || strings.Contains(out, "WARN:") {
			t.Fatalf("unexpected packaging-check diagnostics:\n%s", out)
		}

		cycleCSV := writeTempFixture(t, "cycle_components.csv",
			"component,repo,kind,abstractness,depends_on\n"+
				"svc-a,repo-a,deployable,0.10,svc-b\n"+
				"svc-b,repo-b,deployable,0.10,svc-a\n",
		)
		badOut, badErr := runCLI(t, bin, cycleCSV, "--strict")
		if badErr == nil {
			t.Fatalf("expected packaging-check to reject cyclic CSV, got exit 0:\n%s", badOut)
		}
		if !strings.Contains(badOut, "ERROR:") {
			t.Fatalf("expected ERROR diagnostic on cyclic components CSV, got:\n%s", badOut)
		}
	})

	t.Run("MkDocsNavTargetsExist", func(t *testing.T) {
		f, err := os.Open(filepath.Join(root, "mkdocs.yml"))
		if err != nil {
			t.Fatalf("open mkdocs.yml: %v", err)
		}
		defer f.Close()

		var count int
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			m := mkdocsNavEntryRe.FindStringSubmatch(scanner.Text())
			if len(m) != 2 {
				continue
			}
			count++
			assertNonEmptyFile(t, filepath.Join(root, "docs", filepath.FromSlash(m[1])))
		}
		if err := scanner.Err(); err != nil {
			t.Fatalf("scan mkdocs.yml: %v", err)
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
		matches := readmeDiagramRe.FindAllString(string(raw), -1)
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
			"## Ownership",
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
		workflows := map[string][]string{
			".github/workflows/docs.yml":    {"go vet", "go test", "eventflow-check", "packaging-check"},
			".github/workflows/auditor.yml": {"ci-auditor.yml", "ci-approver.yml"},
			".github/workflows/review.yml":  {"ci-reviewer.yml"},
		}
		for rel, tokens := range workflows {
			fullPath := filepath.Join(root, filepath.FromSlash(rel))
			assertNonEmptyFile(t, fullPath)
			raw, err := os.ReadFile(fullPath)
			if err != nil {
				t.Fatalf("read %s: %v", rel, err)
			}
			content := string(raw)
			for _, tok := range tokens {
				if !strings.Contains(content, tok) {
					t.Errorf("%s missing expected CI gate token %q", rel, tok)
				}
			}
		}
	})
}

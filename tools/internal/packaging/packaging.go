// Package packaging computes Robert C. Martin component metrics (Ca, Ce, I, A, D'),
// detects ADP cycles (Tarjan SCC), and checks Stable Dependencies Principle (SDP) violations.
package packaging

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

// ComponentRow represents one row in components.csv.
type ComponentRow struct {
	Component    string
	Repo         string
	Kind         string
	Abstractness float64
	DependsOn    []string
}

// Metrics holds Martin packaging metrics for a component.
type Metrics struct {
	Component    string
	Repo         string
	Kind         string
	Ca           int
	Ce           int
	Instability  float64
	Abstractness float64
	Distance     float64
}

// Result summarizes packaging analysis.
type Result struct {
	Rows          []ComponentRow
	Metrics       []Metrics
	Cycles        [][]string
	SDPViolations []string
	Warnings      []string
	Errors        []string
}

// CheckFile loads a component CSV file and evaluates ADP, SDP, and D' metrics.
func CheckFile(path string) (Result, error) {
	f, err := os.Open(path)
	if err != nil {
		return Result{}, fmt.Errorf("open components csv %s: %w", path, err)
	}
	defer f.Close()
	return CheckReader(f)
}

// CheckReader parses CSV data and evaluates packaging metrics.
func CheckReader(r io.Reader) (Result, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1
	records, err := cr.ReadAll()
	if err != nil {
		return Result{}, fmt.Errorf("parse csv: %w", err)
	}
	if len(records) < 2 {
		return Result{Errors: []string{"component catalogue contains no data rows"}}, nil
	}

	idx := map[string]int{}
	for i, c := range records[0] {
		idx[strings.TrimSpace(strings.ToLower(c))] = i
	}
	for _, req := range []string{"component", "repo", "kind", "abstractness", "depends_on"} {
		if _, ok := idx[req]; !ok {
			return Result{}, fmt.Errorf("missing required column %q", req)
		}
	}
	get := func(rec []string, k string) string {
		pos, ok := idx[k]
		if !ok || pos >= len(rec) {
			return ""
		}
		return strings.TrimSpace(rec[pos])
	}

	var rows []ComponentRow
	for _, rec := range records[1:] {
		if len(rec) == 0 {
			continue
		}
		aStr := get(rec, "abstractness")
		aVal, err := strconv.ParseFloat(aStr, 64)
		if err != nil {
			return Result{}, fmt.Errorf("invalid abstractness %q for %q: %w", aStr, get(rec, "component"), err)
		}
		var deps []string
		rawDeps := get(rec, "depends_on")
		for _, d := range strings.Split(rawDeps, ";") {
			d = strings.TrimSpace(d)
			if d != "" && d != "-" {
				deps = append(deps, d)
			}
		}
		rows = append(rows, ComponentRow{
			Component:    get(rec, "component"),
			Repo:         get(rec, "repo"),
			Kind:         get(rec, "kind"),
			Abstractness: aVal,
			DependsOn:    deps,
		})
	}
	return CheckRows(rows), nil
}

// CheckRows evaluates metrics, cycles, SDP, and Main Sequence distance.
func CheckRows(rows []ComponentRow) Result {
	res := Result{Rows: rows}
	byName := map[string]ComponentRow{}
	ca := map[string]int{}
	ce := map[string]int{}
	adj := map[string][]string{}

	for _, r := range rows {
		byName[r.Component] = r
		adj[r.Component] = append([]string(nil), r.DependsOn...)
	}
	for _, r := range rows {
		seenDep := map[string]bool{}
		for _, d := range r.DependsOn {
			if seenDep[d] {
				continue
			}
			seenDep[d] = true
			if _, ok := byName[d]; !ok {
				res.Errors = append(res.Errors, fmt.Sprintf("unknown dependency %q referenced by %q", d, r.Component))
				continue
			}
			ce[r.Component]++
			ca[d]++
		}
	}

	instability := map[string]float64{}
	for _, r := range rows {
		total := ca[r.Component] + ce[r.Component]
		inst := 0.0
		if total > 0 {
			inst = float64(ce[r.Component]) / float64(total)
		}
		instability[r.Component] = inst
		dist := math.Abs(r.Abstractness + inst - 1.0)
		m := Metrics{
			Component:    r.Component,
			Repo:         r.Repo,
			Kind:         r.Kind,
			Ca:           ca[r.Component],
			Ce:           ce[r.Component],
			Instability:  inst,
			Abstractness: r.Abstractness,
			Distance:     dist,
		}
		res.Metrics = append(res.Metrics, m)
		if dist > 0.50 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s (%s): D'=%.2f > 0.50 (A=%.2f, I=%.2f)", r.Component, r.Repo, dist, r.Abstractness, inst))
		}
	}

	// SDP: caller depends on callee with higher instability
	for _, r := range rows {
		callerI := instability[r.Component]
		for _, dep := range r.DependsOn {
			if calleeI, ok := instability[dep]; ok {
				if calleeI > callerI+1e-9 {
					msg := fmt.Sprintf("SDP violation: %s (I=%.2f) depends on less stable %s (I=%.2f)", r.Component, callerI, dep, calleeI)
					res.SDPViolations = append(res.SDPViolations, msg)
					res.Warnings = append(res.Warnings, msg)
				}
			}
		}
	}

	// ADP: Tarjan SCC
	for _, scc := range tarjan(rows, adj) {
		if len(scc) > 1 {
			res.Cycles = append(res.Cycles, scc)
			res.Errors = append(res.Errors, fmt.Sprintf("ADP cycle detected: %s", strings.Join(scc, " <-> ")))
		}
	}
	return res
}

func tarjan(rows []ComponentRow, adj map[string][]string) [][]string {
	index := 0
	indices := map[string]int{}
	low := map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	var out [][]string

	names := make([]string, 0, len(rows))
	for _, r := range rows {
		names = append(names, r.Component)
	}
	sort.Strings(names)

	var dfs func(v string)
	dfs = func(v string) {
		indices[v] = index
		low[v] = index
		index++
		stack = append(stack, v)
		onStack[v] = true

		deps := append([]string(nil), adj[v]...)
		sort.Strings(deps)
		for _, w := range deps {
			if _, ok := adj[w]; !ok {
				continue
			}
			if _, seen := indices[w]; !seen {
				dfs(w)
				if low[w] < low[v] {
					low[v] = low[w]
				}
			} else if onStack[w] {
				if indices[w] < low[v] {
					low[v] = indices[w]
				}
			}
		}
		if low[v] == indices[v] {
			var comp []string
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				comp = append(comp, w)
				if w == v {
					break
				}
			}
			sort.Strings(comp)
			out = append(out, comp)
		}
	}

	for _, n := range names {
		if _, seen := indices[n]; !seen {
			dfs(n)
		}
	}
	return out
}

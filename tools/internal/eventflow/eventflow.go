// Package eventflow validates the EV_PNC Kafka topic catalogue against architectural rules R1-R8.
package eventflow

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Services lists the canonical 16 bounded-context services in EV_PNC.
var Services = map[string]bool{
	"api-gateway":      true,
	"consent-audit":    true,
	"consent-decision": true,
	"consent-registry": true,
	"edevlet-bridge":   true,
	"hub-gateway":      true,
	"invoicing":        true,
	"loyalty":          true,
	"ocpi-emsp":        true,
	"payments":         true,
	"pilot-analytics":  true,
	"planner":          true,
	"plugcharge":       true,
	"policy-engine":    true,
	"pricing":          true,
	"telemetry":        true,
}

// PIIKeys are message keys forbidden under ADR-0013 / R3.
var PIIKeys = map[string]bool{
	"driverid":   true,
	"userid":     true,
	"email":      true,
	"phone":      true,
	"msisdn":     true,
	"tckn":       true,
	"nationalid": true,
	"vin":        true,
	"plate":      true,
	"full_name":  true,
	"fullname":   true,
	"iban":       true,
	"pan":        true,
}

// PersonLevelKeys are pseudonymous person keys requiring compacted/state justification (R8).
var PersonLevelKeys = map[string]bool{
	"accountuid": true,
	"driverref":  true,
	"driveruid":  true,
	"useruid":    true,
}

// DeclaredLoops are explicitly approved feedback cycles in the event graph (R7).
var DeclaredLoops = [][]string{
	{"planner", "telemetry"},
}

var (
	reClassAPartitions = regexp.MustCompile(`^[1-9]\d*$`)
	reTopicName        = regexp.MustCompile(`^ev\.[a-z][a-z0-9-]*\.[a-z][a-z0-9-]*\.v\d+$`)
)

// TopicRow represents a normalized row from topics.csv.
type TopicRow struct {
	Line       int
	Topic      string
	Owner      string
	Key        string
	Partitions string
	Cleanup    string
	Retention  string
	Class      string
	DataClass  string
	Consumers  []string
	Note       string
}

// Result captures all errors, warnings, and graph diagnostics produced by Validate.
type Result struct {
	Rows     []TopicRow
	Errors   []string
	Warnings []string
	SCCs     [][]string
}

// ValidateFile loads a topic catalogue CSV file and runs rules R1-R8.
func ValidateFile(path string) (Result, error) {
	f, err := os.Open(path)
	if err != nil {
		return Result{}, fmt.Errorf("open topic csv %s: %w", path, err)
	}
	defer f.Close()
	return ValidateReader(f)
}

// ValidateReader parses CSV data and validates rules R1-R8.
func ValidateReader(r io.Reader) (Result, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1
	records, err := cr.ReadAll()
	if err != nil {
		return Result{}, fmt.Errorf("parse csv: %w", err)
	}
	if len(records) < 2 {
		return Result{Errors: []string{"topic catalogue contains no data rows"}}, nil
	}

	headerIdx := map[string]int{}
	for i, col := range records[0] {
		headerIdx[strings.TrimSpace(strings.ToLower(col))] = i
	}
	requiredCols := []string{"topic", "owner", "key", "partitions", "cleanup", "retention", "class", "data_class", "consumers"}
	for _, col := range requiredCols {
		if _, ok := headerIdx[col]; !ok {
			return Result{}, fmt.Errorf("missing required column %q", col)
		}
	}

	getCol := func(row []string, name string) string {
		idx, ok := headerIdx[name]
		if !ok || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}

	var rows []TopicRow
	for i, rec := range records[1:] {
		if len(rec) == 0 {
			continue
		}
		rawConsumers := getCol(rec, "consumers")
		var consumers []string
		for _, c := range strings.Split(rawConsumers, ";") {
			c = strings.TrimSpace(c)
			if c != "" && c != "-" && strings.ToLower(c) != "none" {
				consumers = append(consumers, c)
			}
		}
		rows = append(rows, TopicRow{
			Line:       i + 2,
			Topic:      getCol(rec, "topic"),
			Owner:      getCol(rec, "owner"),
			Key:        getCol(rec, "key"),
			Partitions: getCol(rec, "partitions"),
			Cleanup:    strings.ToLower(getCol(rec, "cleanup")),
			Retention:  strings.ToLower(getCol(rec, "retention")),
			Class:      getCol(rec, "class"),
			DataClass:  strings.ToLower(getCol(rec, "data_class")),
			Consumers:  consumers,
			Note:       getCol(rec, "note"),
		})
	}
	return ValidateRows(rows), nil
}

// ValidateRows checks rules R1-R8 on parsed topic rows.
func ValidateRows(rows []TopicRow) Result {
	var res Result
	res.Rows = rows

	seenTopics := map[string]int{}
	adj := map[string]map[string]bool{}
	addEdge := func(from, to string) {
		if from == "" || to == "" || from == to {
			return
		}
		if adj[from] == nil {
			adj[from] = map[string]bool{}
		}
		adj[from][to] = true
	}

	for _, row := range rows {
		// Topic naming & R1: unique writer (one owner per topic)
		if row.Topic == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("R1 line %d: empty topic name", row.Line))
			continue
		}
		if !reTopicName.MatchString(row.Topic) {
			res.Warnings = append(res.Warnings, fmt.Sprintf("naming %s: topic should match ev.<context>.<fact>.vN", row.Topic))
		}
		if prevLine, dup := seenTopics[row.Topic]; dup {
			res.Errors = append(res.Errors, fmt.Sprintf("R1 %s: duplicate topic writer definition (lines %d and %d)", row.Topic, prevLine, row.Line))
		}
		seenTopics[row.Topic] = row.Line

		if row.Owner == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("R1 %s: missing owner", row.Topic))
		} else if !Services[row.Owner] {
			res.Errors = append(res.Errors, fmt.Sprintf("R2 %s: unknown owner service %q", row.Topic, row.Owner))
		}

		// R2: known consumer services
		for _, c := range row.Consumers {
			if !Services[c] {
				res.Errors = append(res.Errors, fmt.Sprintf("R2 %s: unknown consumer service %q", row.Topic, c))
			} else if row.Owner != "" {
				addEdge(row.Owner, c)
			}
		}

		// R3: key present and not raw PII
		if row.Key == "" {
			res.Errors = append(res.Errors, fmt.Sprintf("R3 %s: partition key must not be empty", row.Topic))
		} else if PIIKeys[strings.ToLower(row.Key)] {
			res.Errors = append(res.Errors, fmt.Sprintf("R3 %s: key %q looks like personal data (ADR-0013)", row.Topic, row.Key))
		}

		// R4: partitions count sane (>0, warn/error on oversized)
		part, err := strconv.Atoi(row.Partitions)
		if err != nil || !reClassAPartitions.MatchString(row.Partitions) || part <= 0 {
			res.Errors = append(res.Errors, fmt.Sprintf("R4 %s: invalid partitions %q", row.Topic, row.Partitions))
		} else if strings.HasPrefix(strings.ToUpper(row.Class), "A") && part > 12 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("R4 %s: class A control/ledger topic uses %d partitions (>12)", row.Topic, part))
		}

		// R5: cleanup & retention rules
		switch row.Cleanup {
		case "compact":
			// Compacted topics typically omit fixed short delete retention
		case "delete":
			if row.Retention == "" {
				res.Errors = append(res.Errors, fmt.Sprintf("R5 %s: cleanup=delete requires explicit retention", row.Topic))
			}
		case "compact,delete", "delete,compact":
			if row.Retention == "" {
				res.Warnings = append(res.Warnings, fmt.Sprintf("R5 %s: hybrid cleanup without explicit retention", row.Topic))
			}
		default:
			res.Errors = append(res.Errors, fmt.Sprintf("R5 %s: unsupported cleanup policy %q", row.Topic, row.Cleanup))
		}

		// R6: valid data class
		switch row.DataClass {
		case "public", "pseudonymous", "confidential", "restricted":
		default:
			res.Errors = append(res.Errors, fmt.Sprintf("R6 %s: invalid data_class %q", row.Topic, row.DataClass))
		}
		if (row.DataClass == "pseudonymous" || row.DataClass == "restricted") && row.Cleanup == "compact" && !PersonLevelKeys[strings.ToLower(row.Key)] && row.Note == "" {
			res.Warnings = append(res.Warnings, fmt.Sprintf("R6 %s: pseudonymous compacted topic without note", row.Topic))
		}

		// R8: person-level keys on compacted topics must explicitly document snapshot/full-state or tombstone semantics
		if PersonLevelKeys[strings.ToLower(row.Key)] && strings.Contains(row.Cleanup, "compact") {
			noteLower := strings.ToLower(row.Note)
			hasDoc := strings.Contains(noteLower, "tombstone") ||
				strings.Contains(noteLower, "full") ||
				strings.Contains(noteLower, "snapshot") ||
				strings.Contains(noteLower, "latest") ||
				strings.Contains(noteLower, "state") ||
				strings.Contains(noteLower, "erasure")
			if !hasDoc {
				res.Errors = append(res.Errors, fmt.Sprintf("R8 %s: person-level key %q on compacted topic must document full-state/tombstone erasure semantics in note", row.Topic, row.Key))
			}
		}
	}

	// R7: detect undeclared cycles in owner -> consumer graph using Tarjan SCC
	sccs := tarjanSCC(adj)
	for _, scc := range sccs {
		if len(scc) <= 1 {
			continue
		}
		sort.Strings(scc)
		res.SCCs = append(res.SCCs, scc)
		if !isDeclaredLoop(scc) {
			res.Errors = append(res.Errors, fmt.Sprintf("R7 undeclared event loop detected: %s", strings.Join(scc, " <-> ")))
		}
	}
	return res
}

func isDeclaredLoop(scc []string) bool {
	s := append([]string(nil), scc...)
	sort.Strings(s)
	for _, dl := range DeclaredLoops {
		d := append([]string(nil), dl...)
		sort.Strings(d)
		if len(d) == len(s) {
			match := true
			for i := range d {
				if d[i] != s[i] {
					match = false
					break
				}
			}
			if match {
				return true
			}
		}
	}
	return false
}

func tarjanSCC(adj map[string]map[string]bool) [][]string {
	index := 0
	indices := map[string]int{}
	lowlink := map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	var sccs [][]string

	nodesSet := map[string]bool{}
	for u, vs := range adj {
		nodesSet[u] = true
		for v := range vs {
			nodesSet[v] = true
		}
	}
	nodes := make([]string, 0, len(nodesSet))
	for n := range nodesSet {
		nodes = append(nodes, n)
	}
	sort.Strings(nodes)

	var strongConnect func(v string)
	strongConnect = func(v string) {
		indices[v] = index
		lowlink[v] = index
		index++
		stack = append(stack, v)
		onStack[v] = true

		neighbors := make([]string, 0, len(adj[v]))
		for w := range adj[v] {
			neighbors = append(neighbors, w)
		}
		sort.Strings(neighbors)
		for _, w := range neighbors {
			if _, seen := indices[w]; !seen {
				strongConnect(w)
				if lowlink[w] < lowlink[v] {
					lowlink[v] = lowlink[w]
				}
			} else if onStack[w] {
				if indices[w] < lowlink[v] {
					lowlink[v] = indices[w]
				}
			}
		}

		if lowlink[v] == indices[v] {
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
			sccs = append(sccs, comp)
		}
	}

	for _, n := range nodes {
		if _, seen := indices[n]; !seen {
			strongConnect(n)
		}
	}
	return sccs
}

package eventflow

import (
	"path/filepath"
	"strings"
	"testing"
)

func baseRow() TopicRow {
	return TopicRow{
		Line:       2,
		Topic:      "ev.roaming.location-changed.v1",
		Owner:      "ocpi-emsp",
		Key:        "locationUid",
		Partitions: "6",
		Cleanup:    "compact",
		Retention:  "",
		Class:      "B-state",
		DataClass:  "public",
		Consumers:  []string{"telemetry", "pilot-analytics"},
		Note:       "P1-07 change events",
	}
}

func TestRealTopicsCatalogueStrict(t *testing.T) {
	path := filepath.Join("..", "..", "..", "docs", "architecture", "kafka-backend", "tools", "topics.csv")
	res, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("ValidateFile(%s): %v", path, err)
	}
	if len(res.Rows) < 10 {
		t.Fatalf("expected >= 10 topic rows, got %d", len(res.Rows))
	}
	if len(res.Errors) > 0 {
		t.Fatalf("unexpected errors on real topics.csv: %v", res.Errors)
	}
	if len(res.Warnings) > 0 {
		t.Fatalf("unexpected warnings on real topics.csv: %v", res.Warnings)
	}
}

func TestR1DuplicateWriterRejected(t *testing.T) {
	r1 := baseRow()
	r2 := baseRow()
	r2.Line = 3
	r2.Owner = "hub-gateway"
	res := ValidateRows([]TopicRow{r1, r2})
	assertHasErr(t, res, "R1")
}

func TestR2UnknownOwnerAndConsumerRejected(t *testing.T) {
	r := baseRow()
	r.Owner = "unknown-svc"
	r.Consumers = []string{"ghost-consumer"}
	res := ValidateRows([]TopicRow{r})
	assertHasErr(t, res, "R2")
}

func TestR3EmptyAndPIIKeyRejected(t *testing.T) {
	rEmpty := baseRow()
	rEmpty.Key = ""
	assertHasErr(t, ValidateRows([]TopicRow{rEmpty}), "R3")

	rPII := baseRow()
	rPII.Key = "tckn"
	assertHasErr(t, ValidateRows([]TopicRow{rPII}), "R3")
}

func TestR4PartitionValidationAndClassAWarning(t *testing.T) {
	rBad := baseRow()
	rBad.Partitions = "0"
	assertHasErr(t, ValidateRows([]TopicRow{rBad}), "R4")

	rWarn := baseRow()
	rWarn.Class = "A-ledger"
	rWarn.Partitions = "24"
	res := ValidateRows([]TopicRow{rWarn})
	if len(res.Errors) != 0 {
		t.Fatalf("expected 0 errors, got %v", res.Errors)
	}
	if len(res.Warnings) == 0 {
		t.Fatalf("expected R4 warning for Class A >12 partitions")
	}
}

func TestR5CleanupDeleteRequiresRetention(t *testing.T) {
	r := baseRow()
	r.Cleanup = "delete"
	r.Retention = ""
	assertHasErr(t, ValidateRows([]TopicRow{r}), "R5")

	r.Retention = "7d"
	if res := ValidateRows([]TopicRow{r}); len(res.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", res.Errors)
	}
}

func TestR6InvalidDataClassRejected(t *testing.T) {
	r := baseRow()
	r.DataClass = "secret-ish"
	assertHasErr(t, ValidateRows([]TopicRow{r}), "R6")
}

func TestR7DeclaredLoopAllowedAndUndeclaredRejected(t *testing.T) {
	// planner <-> telemetry is declared
	r1 := TopicRow{
		Line: 2, Topic: "ev.plan.trip-planned.v1", Owner: "planner", Key: "tripUid",
		Partitions: "6", Cleanup: "delete", Retention: "7d", Class: "C-volume",
		DataClass: "pseudonymous", Consumers: []string{"telemetry"}, Note: "ok",
	}
	r2 := TopicRow{
		Line: 3, Topic: "ev.telemetry.occupancy-updated.v1", Owner: "telemetry", Key: "evseUid",
		Partitions: "6", Cleanup: "compact", Retention: "", Class: "B-state",
		DataClass: "public", Consumers: []string{"planner"}, Note: "ok",
	}
	res := ValidateRows([]TopicRow{r1, r2})
	if len(res.Errors) != 0 {
		t.Fatalf("declared planner<->telemetry loop should pass, got: %v", res.Errors)
	}

	// hub-gateway <-> plugcharge is NOT declared
	u1 := TopicRow{
		Line: 4, Topic: "ev.hub.authorization-decided.v1", Owner: "hub-gateway", Key: "sessionUid",
		Partitions: "6", Cleanup: "delete", Retention: "30d", Class: "A-ledger",
		DataClass: "pseudonymous", Consumers: []string{"plugcharge"}, Note: "ok",
	}
	u2 := TopicRow{
		Line: 5, Topic: "ev.pnc.contract-requested.v1", Owner: "plugcharge", Key: "sessionUid",
		Partitions: "6", Cleanup: "delete", Retention: "30d", Class: "A-ledger",
		DataClass: "pseudonymous", Consumers: []string{"hub-gateway"}, Note: "ok",
	}
	assertHasErr(t, ValidateRows([]TopicRow{u1, u2}), "R7")
}

func TestR8PersonLevelCompactedSemantics(t *testing.T) {
	rBad := TopicRow{
		Line: 2, Topic: "ev.policy.policy-changed.v1", Owner: "policy-engine", Key: "driverRef",
		Partitions: "6", Cleanup: "compact", Retention: "", Class: "B-state",
		DataClass: "pseudonymous", Consumers: []string{"hub-gateway"}, Note: "raw delta only",
	}
	assertHasErr(t, ValidateRows([]TopicRow{rBad}), "R8")

	rGood := rBad
	rGood.Note = "full-state policy snapshot with tombstone erasure"
	if res := ValidateRows([]TopicRow{rGood}); len(res.Errors) != 0 {
		t.Fatalf("expected R8 to pass with full-state/tombstone note, got: %v", res.Errors)
	}
}

func TestValidateFileAndReaderEdgeCases(t *testing.T) {
	if _, err := ValidateFile(filepath.Join(t.TempDir(), "does-not-exist.csv")); err == nil {
		t.Fatalf("expected error for missing file")
	}

	if _, err := ValidateReader(strings.NewReader("\"unclosed quote")); err == nil {
		t.Fatalf("expected csv parse error")
	}

	emptyRes, err := ValidateReader(strings.NewReader("topic,owner,key,partitions,cleanup,retention,class,data_class,consumers\n"))
	if err != nil {
		t.Fatalf("unexpected error for header-only csv: %v", err)
	}
	if len(emptyRes.Errors) == 0 {
		t.Fatalf("expected error for empty data rows")
	}

	if _, err := ValidateReader(strings.NewReader("topic,owner\nev.a.b.v1,ocpi-emsp\n")); err == nil {
		t.Fatalf("expected missing required column error")
	}
}

func TestValidateRowsAdditionalBranches(t *testing.T) {
	// Empty topic name, missing owner, bad naming, hybrid cleanup without retention,
	// unsupported cleanup, and pseudonymous compacted without note.
	rows := []TopicRow{
		{Line: 2, Topic: ""},
		{
			Line: 3, Topic: "bad_topic_name", Owner: "", Key: "sessionUid",
			Partitions: "6", Cleanup: "compact,delete", Retention: "",
			Class: "B-state", DataClass: "public", Consumers: nil, Note: "",
		},
		{
			Line: 4, Topic: "ev.roaming.bad-cleanup.v1", Owner: "ocpi-emsp", Key: "sessionUid",
			Partitions: "6", Cleanup: "truncate", Retention: "",
			Class: "B-state", DataClass: "public", Consumers: nil, Note: "",
		},
		{
			Line: 5, Topic: "ev.roaming.pseudo-compact.v1", Owner: "ocpi-emsp", Key: "sessionUid",
			Partitions: "6", Cleanup: "compact", Retention: "",
			Class: "B-state", DataClass: "pseudonymous", Consumers: []string{"ocpi-emsp"}, Note: "",
		},
	}
	res := ValidateRows(rows)
	assertHasErr(t, res, "empty topic name")
	assertHasErr(t, res, "missing owner")
	assertHasErr(t, res, "unsupported cleanup policy")

	joinedWarn := strings.Join(res.Warnings, "\n")
	for _, expected := range []string{"naming bad_topic_name", "hybrid cleanup without explicit retention", "pseudonymous compacted topic without note"} {
		if !strings.Contains(joinedWarn, expected) {
			t.Errorf("expected warning containing %q, got:\n%s", expected, joinedWarn)
		}
	}
}

func assertHasErr(t *testing.T, res Result, code string) {
	t.Helper()
	for _, e := range res.Errors {
		if strings.Contains(e, code) {
			return
		}
	}
	t.Fatalf("expected error containing %q, got %v", code, res.Errors)
}

package report

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseAndLoad(t *testing.T) {
	const body = `{
		"machine": "AUT000042",
		"operator": "Jane Doe",
		"recipe": "finish-pass-v2",
		"completedAt": "2026-12-18T21:09:00Z",
		"result": true,
		"reportDirectory": "out",
		"tools": [{"name": "ASX000007", "completedCycles": 12}],
		"process": {
			"steps": [{
				"index": 1,
				"description": "Confirm fixture",
				"completeAt": "2026-12-18T21:00:00Z",
				"result": true,
				"taskType": "check",
				"outputType": "result_only"
			}]
		}
	}`
	r, err := Parse([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if r.Machine != "AUT000042" || !r.Result || r.Operator != "Jane Doe" {
		t.Fatalf("unexpected report: %+v", r)
	}
	if r.CompletedAt.UTC() != time.Date(2026, 12, 18, 21, 9, 0, 0, time.UTC) {
		t.Fatalf("completedAt = %v", r.CompletedAt)
	}

	path := filepath.Join(t.TempDir(), "report.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Recipe != "finish-pass-v2" {
		t.Fatalf("recipe = %q", loaded.Recipe)
	}
}

func TestParseMissingProcess(t *testing.T) {
	_, err := Parse([]byte(`{
		"machine": "AUT000042",
		"operator": "Jane",
		"recipe": "r",
		"completedAt": "2026-12-18T21:09:00Z",
		"result": false,
		"reportDirectory": "out",
		"process": {}
	}`))
	if err == nil {
		t.Fatal("expected error")
	}
}

package report

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/markrobsonai/machine_report/internal/perm"
)

func TestParseAndLoad(t *testing.T) {
	const body = `{
		"machine": "AUT0099",
		"machineDescription": "Box Closer A",
		"operator": "Jane Doe",
		"recipe": "AUT200001",
		"recipeDescription": "Finish pass v2",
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
	if r.Machine != "AUT0099" || r.MachineDescription != "Box Closer A" || !r.Result || r.Operator != "Jane Doe" {
		t.Fatalf("unexpected report: %+v", r)
	}
	if r.machineLabel() != "AUT0099 - Box Closer A" {
		t.Fatalf("machineLabel = %q", r.machineLabel())
	}
	if r.CompletedAt.UTC() != time.Date(2026, 12, 18, 21, 9, 0, 0, time.UTC) {
		t.Fatalf("completedAt = %v", r.CompletedAt)
	}

	path := filepath.Join(t.TempDir(), "report.json")
	if err := os.WriteFile(path, []byte(body), perm.OwnerRWGroupROtherR); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Recipe != "AUT200001" || loaded.RecipeDescription != "Finish pass v2" {
		t.Fatalf("recipe = %q %q", loaded.Recipe, loaded.RecipeDescription)
	}
	if loaded.recipeLabel() != "AUT200001 - Finish pass v2" {
		t.Fatalf("recipeLabel = %q", loaded.recipeLabel())
	}
}

func TestParseRetriesAndStepSummary(t *testing.T) {
	body := `{
		"machine": "AUT0099",
		"machineDescription": "Box Closer A",
		"operator": "Jane",
		"recipe": "AUT200001",
		"recipeDescription": "Finish pass v2",
		"completedAt": "2026-12-18T21:09:00Z",
		"result": true,
		"reportDirectory": "out",
		"process": {
			"steps": [{
				"index": 1,
				"description": "Vision check",
				"completeAt": "2026-12-18T21:00:00Z",
				"result": true,
				"taskType": "vision",
				"outputType": "image",
				"dataPath": "final.png",
				"retries": 2
			}],
			"subProcesses": [{
				"name": "finish",
				"steps": [{
					"index": 2,
					"description": "Measure",
					"completeAt": "2026-12-18T21:01:00Z",
					"result": false,
					"taskType": "measure",
					"outputType": "result_only"
				}]
			}]
		}
	}`
	r, err := Parse([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if r.Process.Steps[0].Retries != 2 {
		t.Fatalf("retries = %d", r.Process.Steps[0].Retries)
	}
	sum := r.summarizeSteps()
	if sum.Total != 2 || sum.Passed != 1 || sum.Failed != 1 || sum.Retries != 2 {
		t.Fatalf("summary = %+v", sum)
	}
}

func TestParseMissingProcess(t *testing.T) {
	_, err := Parse([]byte(`{
		"machine": "AUT0099",
		"machineDescription": "Box Closer A",
		"operator": "Jane",
		"recipe": "AUT200001",
		"recipeDescription": "Finish pass v2",
		"completedAt": "2026-12-18T21:09:00Z",
		"result": false,
		"reportDirectory": "out",
		"process": {}
	}`))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseInvalidMachineName(t *testing.T) {
	body := `{
		"machine": "AUT000042",
		"operator": "Jane",
		"recipe": "AUT200001",
		"recipeDescription": "Finish pass v2",
		"completedAt": "2026-12-18T21:09:00Z",
		"result": true,
		"reportDirectory": "out",
		"process": {
			"steps": [{
				"index": 1,
				"description": "x",
				"completeAt": "2026-12-18T21:00:00Z",
				"result": true,
				"taskType": "check",
				"outputType": "result_only"
			}]
		}
	}`
	if _, err := Parse([]byte(body)); err == nil {
		t.Fatal("expected error for six-digit machine name")
	}
}

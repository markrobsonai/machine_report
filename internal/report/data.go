package report

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/markrobsonai/machine_report/internal/graph"
)

// Report is the machine output JSON used to generate a PDF.
type Report struct {
	Machine         string    `json:"machine"`
	Operator        string    `json:"operator"`
	Recipe          string    `json:"recipe"`
	CompletedAt     time.Time `json:"completedAt"`
	Result          bool      `json:"result"`
	ReportDirectory string    `json:"reportDirectory"`
	Tools           []Tool    `json:"tools"`
	Process         Process   `json:"process"`
}

// Tool is a tool used during the task.
type Tool struct {
	Name            string `json:"name"`
	CompletedCycles int    `json:"completedCycles"`
}

// Process holds ungrouped steps and optional sub-process groups.
type Process struct {
	Steps        []Step       `json:"steps"`
	SubProcesses []SubProcess `json:"subProcesses"`
}

// SubProcess is a named group of steps.
type SubProcess struct {
	Name  string `json:"name"`
	Steps []Step `json:"steps"`
}

// Step is one recorded process step.
type Step struct {
	Index       int                 `json:"index"`
	Description string              `json:"description"`
	CompleteAt  time.Time           `json:"completeAt"`
	Result      bool                `json:"result"`
	TaskType    string              `json:"taskType"`
	OutputType  string              `json:"outputType"`
	DataPath    string              `json:"dataPath,omitempty"`
	Format      []graph.TraceFormat `json:"format,omitempty"`
}

// Load reads machine-output JSON from path.
func Load(path string) (*Report, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load report %s: %w", path, err)
	}
	return Parse(data)
}

// Parse unmarshals machine-output JSON from bytes.
func Parse(data []byte) (*Report, error) {
	var r Report
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("parse report: %w", err)
	}
	if err := r.validate(); err != nil {
		return nil, err
	}
	return &r, nil
}

func (r Report) validate() error {
	if r.Machine == "" {
		return fmt.Errorf("machine is required")
	}
	if r.Operator == "" {
		return fmt.Errorf("operator is required")
	}
	if r.Recipe == "" {
		return fmt.Errorf("recipe is required")
	}
	if r.CompletedAt.IsZero() {
		return fmt.Errorf("completedAt is required")
	}
	if r.ReportDirectory == "" {
		return fmt.Errorf("reportDirectory is required")
	}
	if len(r.Process.Steps) == 0 && len(r.Process.SubProcesses) == 0 {
		return fmt.Errorf("process must include steps and/or subProcesses")
	}
	return nil
}

func resultLabel(pass bool) string {
	if pass {
		return "PASS"
	}
	return "FAIL"
}

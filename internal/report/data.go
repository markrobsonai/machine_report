package report

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/markrobsonai/machine_report/internal/graph"
)

// Report is the machine output JSON used to generate a PDF.
type Report struct {
	Machine            string    `json:"machine"`
	MachineDescription string    `json:"machineDescription"`
	Operator           string    `json:"operator"`
	Recipe             string    `json:"recipe"`
	RecipeDescription  string    `json:"recipeDescription"`
	CompletedAt        time.Time `json:"completedAt"`
	Result             bool      `json:"result"`
	ReportDirectory    string    `json:"reportDirectory"`
	Tools              []Tool    `json:"tools"`
	Process            Process   `json:"process"`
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

const (
	LayoutSingle = "single"
	LayoutDouble = "double"
)

// SubProcess is a named group of steps.
type SubProcess struct {
	Name   string `json:"name"`
	Layout string `json:"layout,omitempty"`
	Steps  []Step `json:"steps"`
}

func (s SubProcess) columns() int {
	if s.Layout == LayoutDouble {
		return 2
	}
	return 1
}

// Step is one recorded process step.
type Step struct {
	Index       int                 `json:"index"`
	Description string              `json:"description"`
	CompleteAt  time.Time           `json:"completeAt"`
	Result      bool                `json:"result"`
	TaskType    string              `json:"taskType"`
	OutputType  string              `json:"outputType"`
	Retries     int                 `json:"retries,omitempty"`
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
	if err := validateMachineName(r.Machine); err != nil {
		return err
	}
	if strings.TrimSpace(r.MachineDescription) == "" {
		return fmt.Errorf("machineDescription is required")
	}
	if r.Operator == "" {
		return fmt.Errorf("operator is required")
	}
	if err := validateRecipeID(r.Recipe); err != nil {
		return err
	}
	if strings.TrimSpace(r.RecipeDescription) == "" {
		return fmt.Errorf("recipeDescription is required")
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
	for _, s := range r.allSteps() {
		if s.Retries < 0 {
			return fmt.Errorf("step %d retries must be >= 0", s.Index)
		}
	}
	for _, sub := range r.Process.SubProcesses {
		if sub.Layout != "" && sub.Layout != LayoutSingle && sub.Layout != LayoutDouble {
			return fmt.Errorf("subProcess %q layout must be %q or %q", sub.Name, LayoutSingle, LayoutDouble)
		}
	}
	return nil
}

func (r Report) machineLabel() string {
	return r.Machine + " - " + r.MachineDescription
}

func (r Report) recipeLabel() string {
	return r.Recipe + " - " + r.RecipeDescription
}

func validateMachineName(name string) error {
	if name == "" {
		return fmt.Errorf("machine is required")
	}
	if len(name) != 7 || !strings.HasPrefix(name, "AUT") {
		return fmt.Errorf("machine must be AUT followed by four digits, e.g. AUT0099")
	}
	n, err := strconv.Atoi(name[3:])
	if err != nil || n < 1 {
		return fmt.Errorf("machine must be AUT followed by four digits, e.g. AUT0099")
	}
	return nil
}

func validateRecipeID(id string) error {
	if id == "" {
		return fmt.Errorf("recipe is required")
	}
	if len(id) != 9 || !strings.HasPrefix(id, "AUT2") {
		return fmt.Errorf("recipe must be AUT2 followed by five digits, e.g. AUT200001")
	}
	n, err := strconv.Atoi(id[4:])
	if err != nil || n < 1 {
		return fmt.Errorf("recipe must be AUT2 followed by five digits, e.g. AUT200001")
	}
	return nil
}

func (r Report) allSteps() []Step {
	var steps []Step
	steps = append(steps, r.Process.Steps...)
	for _, sub := range r.Process.SubProcesses {
		steps = append(steps, sub.Steps...)
	}
	return steps
}

type stepSummary struct {
	Total   int
	Passed  int
	Failed  int
	Retries int
}

func (r Report) summarizeSteps() stepSummary {
	var s stepSummary
	for _, st := range r.allSteps() {
		s.Total++
		if st.Result {
			s.Passed++
		} else {
			s.Failed++
		}
		s.Retries += st.Retries
	}
	return s
}

func resultLabel(pass bool) string {
	if pass {
		return "PASS"
	}
	return "FAIL"
}

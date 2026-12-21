package report

import (
	"archive/zip"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/markrobsonai/machine_report/internal/config"
	"github.com/markrobsonai/machine_report/internal/graph"
	"github.com/markrobsonai/machine_report/internal/perm"
)

func TestGenerateZipIncludesPDFAndMedia(t *testing.T) {
	dir := t.TempDir()
	logo := writePNG(t, filepath.Join(dir, "logo.png"), color.RGBA{R: 0, G: 80, B: 160, A: 255})
	pass := writePNG(t, filepath.Join(dir, "pass.png"), color.RGBA{R: 0, G: 160, B: 60, A: 255})
	fail := writePNG(t, filepath.Join(dir, "fail.png"), color.RGBA{R: 180, G: 20, B: 20, A: 255})
	_ = writePNG(t, filepath.Join(dir, "align.png"), color.RGBA{R: 10, G: 10, B: 10, A: 255})
	csvPath := filepath.Join(dir, "press_trace.csv")
	if err := os.WriteFile(csvPath, []byte("force,limit\n1,2\n2,2\n3,2\n4,2\n"), perm.OwnerRWGroupROtherR); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "reports")

	rep := &Report{
		Machine:            "AUT0099",
		MachineDescription: "Box Closer A",
		Operator:           "Jane Doe",
		Recipe:             "AUT200001",
		RecipeDescription:  "Finish pass v2",
		CompletedAt:        time.Date(2026, 12, 18, 21, 9, 0, 0, time.UTC),
		Result:             true,
		ReportDirectory:    out,
		Process: Process{
			SubProcesses: []SubProcess{{
				Name:   "calibration",
				Layout: LayoutDouble,
				Steps: []Step{
					{
						Index:       1,
						Description: "Alignment",
						CompleteAt:  time.Date(2026, 12, 18, 21, 5, 0, 0, time.UTC),
						Result:      true,
						TaskType:    "capture",
						OutputType:  OutputImage,
						DataPath:    "align.png",
					},
					{
						Index:       2,
						Description: "Press trace",
						CompleteAt:  time.Date(2026, 12, 18, 21, 8, 0, 0, time.UTC),
						Result:      true,
						TaskType:    "trace",
						OutputType:  OutputGraph,
						DataPath:    "press_trace.csv",
						Format: []graph.TraceFormat{{
							Plot: 0, Color: "#1F77B4", LineThickness: 2,
							Markers: graph.MarkerCircle, MarkerSpacing: 1,
						}},
					},
				},
			}},
		},
	}
	cfg := &config.Config{CompanyLogo: logo, PassImage: pass, FailImage: fail, WatchFile: "inbox.json"}
	zipPath, err := Generate(rep, cfg, GenerateOptions{BaseDir: dir})
	if err != nil {
		t.Fatal(err)
	}

	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	names := map[string]bool{}
	for _, f := range r.File {
		names[f.Name] = true
	}
	if !names["report.pdf"] {
		t.Fatalf("zip missing report.pdf: %v", names)
	}
	foundImage, foundGraph := false, false
	for name := range names {
		switch {
		case strings.HasPrefix(name, "images/"):
			foundImage = true
		case strings.HasPrefix(name, "graphs/"):
			foundGraph = true
		}
	}
	if !foundImage {
		t.Fatalf("zip missing image: %v", names)
	}
	if !foundGraph {
		t.Fatalf("zip missing graph: %v", names)
	}
}

func TestParseLayout(t *testing.T) {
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
			"subProcesses": [{
				"name": "calibration",
				"layout": "double",
				"steps": [{
					"index": 1,
					"description": "x",
					"completeAt": "2026-12-18T21:00:00Z",
					"result": true,
					"taskType": "check",
					"outputType": "result_only"
				}]
			}]
		}
	}`
	r, err := Parse([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	if r.Process.SubProcesses[0].Layout != LayoutDouble {
		t.Fatalf("layout = %q", r.Process.SubProcesses[0].Layout)
	}
}

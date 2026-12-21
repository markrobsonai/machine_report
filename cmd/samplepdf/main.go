package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/markrobsonai/machine_report/internal/config"
	"github.com/markrobsonai/machine_report/internal/graph"
	"github.com/markrobsonai/machine_report/internal/perm"
	"github.com/markrobsonai/machine_report/internal/report"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "samplepdf: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	outDir := "outputs"
	assetDir := filepath.Join(outDir, "assets")
	srcDir := filepath.Join(outDir, "source")
	if err := os.MkdirAll(assetDir, perm.OwnerRWXGroupRXOtherRX); err != nil {
		return err
	}
	if err := os.MkdirAll(srcDir, perm.OwnerRWXGroupRXOtherRX); err != nil {
		return err
	}

	logo := filepath.Join(assetDir, "company_logo.png")
	pass := filepath.Join(assetDir, "pass.png")
	fail := filepath.Join(assetDir, "fail.png")
	if err := writePNG(logo, color.RGBA{R: 0, G: 70, B: 140, A: 255}); err != nil {
		return err
	}
	if err := writePNG(pass, color.RGBA{R: 20, G: 150, B: 70, A: 255}); err != nil {
		return err
	}
	if err := writePNG(fail, color.RGBA{R: 180, G: 30, B: 30, A: 255}); err != nil {
		return err
	}
	if err := writePNG(filepath.Join(srcDir, "align.png"), color.RGBA{R: 40, G: 40, B: 40, A: 255}); err != nil {
		return err
	}
	csv := "force,limit\n1,2\n1.5,2\n2,2\n2.5,2\n3,2\n3.5,2\n4,2\n"
	if err := os.WriteFile(filepath.Join(srcDir, "press_trace.csv"), []byte(csv), perm.OwnerRWGroupROtherR); err != nil {
		return err
	}

	cfg := &config.Config{
		CompanyLogo: logo,
		PassImage:   pass,
		FailImage:   fail,
		WatchFile:   "inbox/report.json",
	}
	rep := sampleReport(outDir)
	path, err := report.Generate(rep, cfg, report.GenerateOptions{
		GeneratedAt: time.Now(),
		BaseDir:     srcDir,
	})
	if err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}

func sampleReport(outDir string) *report.Report {
	completed := time.Date(2026, 12, 18, 21, 9, 0, 0, time.UTC)
	return &report.Report{
		Machine:            "AUT0099",
		MachineDescription: "Box Closer A",
		Operator:           "Jane Doe",
		Recipe:             "AUT200001",
		RecipeDescription:  "Finish pass v2",
		CompletedAt:        completed,
		Result:             true,
		ReportDirectory:    outDir,
		Tools: []report.Tool{
			{Name: "ASX000007", CompletedCycles: 12},
			{Name: "ASX000019", CompletedCycles: 3},
		},
		Process: report.Process{
			Steps: []report.Step{{
				Index:       1,
				Description: "Confirm fixture is seated",
				CompleteAt:  time.Date(2026, 12, 18, 21, 0, 0, 0, time.UTC),
				Result:      true,
				TaskType:    "check",
				OutputType:  "result_only",
			}},
			SubProcesses: []report.SubProcess{{
				Name:   "calibration",
				Layout: report.LayoutDouble,
				Steps: []report.Step{
					{
						Index:       2,
						Description: "Capture alignment image",
						CompleteAt:  time.Date(2026, 12, 18, 21, 5, 0, 0, time.UTC),
						Result:      true,
						TaskType:    "capture",
						OutputType:  report.OutputImage,
						DataPath:    "align.png",
						Retries:     2,
					},
					{
						Index:       3,
						Description: "Press force over time",
						CompleteAt:  time.Date(2026, 12, 18, 21, 8, 0, 0, time.UTC),
						Result:      true,
						TaskType:    "trace",
						OutputType:  report.OutputGraph,
						DataPath:    "press_trace.csv",
						Format: []graph.TraceFormat{{
							Plot: 0, Color: "#1F77B4", LineThickness: 2,
							Markers: graph.MarkerCircle, MarkerSpacing: 2,
						}, {
							Plot: 0, Color: "#D62728", LineThickness: 1,
							Markers: graph.MarkerNone, MarkerSpacing: 0,
						}},
					},
				},
			}},
		},
	}
}

func writePNG(path string, c color.RGBA) error {
	img := image.NewRGBA(image.Rect(0, 0, 160, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 160; x++ {
			img.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

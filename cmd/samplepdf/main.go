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
	if err := os.MkdirAll(assetDir, 0o755); err != nil {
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

	cfg := &config.Config{
		CompanyLogo: logo,
		PassImage:   pass,
		FailImage:   fail,
	}
	rep := sampleReport(outDir)
	path, err := report.WritePDF(rep, cfg, report.RenderOptions{
		GeneratedAt: time.Now(),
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
		Machine:         "AUT000042",
		Operator:        "Jane Doe",
		Recipe:          "finish-pass-v2",
		CompletedAt:     completed,
		Result:          true,
		ReportDirectory: outDir,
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
				Name: "calibration",
				Steps: []report.Step{
					{
						Index:       2,
						Description: "Capture alignment image",
						CompleteAt:  time.Date(2026, 12, 18, 21, 5, 0, 0, time.UTC),
						Result:      true,
						TaskType:    "capture",
						OutputType:  "image",
						DataPath:    "align.png",
					},
					{
						Index:       3,
						Description: "Press force over time",
						CompleteAt:  time.Date(2026, 12, 18, 21, 8, 0, 0, time.UTC),
						Result:      true,
						TaskType:    "trace",
						OutputType:  "graph",
						DataPath:    "press_trace.csv",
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

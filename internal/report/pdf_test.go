package report

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/markrobsonai/machine_report/internal/config"
)

func TestRenderPDF(t *testing.T) {
	dir := t.TempDir()
	logo := writePNG(t, filepath.Join(dir, "logo.png"), color.RGBA{R: 0, G: 80, B: 160, A: 255})
	pass := writePNG(t, filepath.Join(dir, "pass.png"), color.RGBA{R: 0, G: 160, B: 60, A: 255})
	fail := writePNG(t, filepath.Join(dir, "fail.png"), color.RGBA{R: 180, G: 20, B: 20, A: 255})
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
		Tools:              []Tool{{Name: "ASX000007", CompletedCycles: 12}},
		Process: Process{
			Steps: []Step{{
				Index:       1,
				Description: "Confirm fixture",
				CompleteAt:  time.Date(2026, 12, 18, 21, 0, 0, 0, time.UTC),
				Result:      true,
				TaskType:    "check",
				OutputType:  "result_only",
			}},
			SubProcesses: []SubProcess{{
				Name: "calibration",
				Steps: []Step{{
					Index:       2,
					Description: "Capture alignment",
					CompleteAt:  time.Date(2026, 12, 18, 21, 5, 0, 0, time.UTC),
					Result:      true,
					TaskType:    "capture",
					OutputType:  "image",
					DataPath:    "align.png",
				}},
			}},
		},
	}
	cfg := &config.Config{CompanyLogo: logo, PassImage: pass, FailImage: fail}

	data, err := RenderPDF(rep, cfg, RenderOptions{
		Version:     "test-0.1.0",
		GeneratedAt: time.Date(2026, 12, 18, 22, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatalf("output is not a PDF, starts with %q", data[:min(8, len(data))])
	}

	path, err := WritePDF(rep, cfg, RenderOptions{Version: "test-0.1.0"})
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 {
		t.Fatal("wrote empty pdf")
	}
}

func writePNG(t *testing.T, path string, c color.RGBA) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	return path
}

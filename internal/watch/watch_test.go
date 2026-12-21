package watch

import (
	"archive/zip"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/markrobsonai/machine_report/internal/config"
	"github.com/markrobsonai/machine_report/internal/perm"
)

func TestProcessFile(t *testing.T) {
	dir := t.TempDir()
	logo := writePNG(t, filepath.Join(dir, "logo.png"), color.RGBA{R: 0, G: 80, B: 160, A: 255})
	pass := writePNG(t, filepath.Join(dir, "pass.png"), color.RGBA{R: 0, G: 160, B: 60, A: 255})
	fail := writePNG(t, filepath.Join(dir, "fail.png"), color.RGBA{R: 180, G: 20, B: 20, A: 255})
	out := filepath.Join(dir, "out")
	jsonPath := filepath.Join(dir, "report.json")
	body := `{
		"machine": "AUT0099",
		"machineDescription": "Box Closer A",
		"operator": "Jane Doe",
		"recipe": "AUT200001",
		"recipeDescription": "Finish pass v2",
		"completedAt": "2026-12-18T21:09:00Z",
		"result": true,
		"reportDirectory": "` + filepath.ToSlash(out) + `",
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
	if err := os.WriteFile(jsonPath, []byte(body), perm.OwnerRWGroupROtherR); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{CompanyLogo: logo, PassImage: pass, FailImage: fail, WatchFile: jsonPath}
	zipPath, err := ProcessFile(cfg, jsonPath)
	if err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	found := false
	for _, f := range r.File {
		if f.Name == "report.pdf" {
			found = true
		}
	}
	if !found {
		t.Fatal("zip missing report.pdf")
	}
}

func writePNG(t *testing.T, path string, c color.RGBA) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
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

func TestFileHashMissing(t *testing.T) {
	_, err := fileHash(filepath.Join(t.TempDir(), "missing.json"))
	if err == nil {
		t.Fatal("expected error")
	}
}

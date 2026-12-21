package report

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/markrobsonai/machine_report/internal/config"
	"github.com/markrobsonai/machine_report/internal/perm"
)

// GenerateOptions controls full report generation (media, PDF, zip).
type GenerateOptions struct {
	Version     string
	GeneratedAt time.Time
	BaseDir     string
}

// Generate prepares graphs and images, renders the PDF, and writes a zip
// containing the PDF plus result media to reportDirectory.
func Generate(rep *Report, cfg *config.Config, opts GenerateOptions) (string, error) {
	if rep == nil {
		return "", fmt.Errorf("report is nil")
	}
	if cfg == nil {
		return "", fmt.Errorf("config is nil")
	}
	if err := os.MkdirAll(rep.ReportDirectory, perm.OwnerRWXGroupRXOtherRX); err != nil {
		return "", fmt.Errorf("create report directory %s: %w", rep.ReportDirectory, err)
	}

	workDir, err := os.MkdirTemp(rep.ReportDirectory, "media-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(workDir)

	media, artifacts, err := PrepareMedia(rep, opts.BaseDir, workDir)
	if err != nil {
		return "", err
	}

	pdfBytes, err := RenderPDF(rep, cfg, RenderOptions{
		Version:     opts.Version,
		GeneratedAt: opts.GeneratedAt,
		Media:       media,
	})
	if err != nil {
		return "", err
	}
	pdfPath := filepath.Join(workDir, "report.pdf")
	if err := os.WriteFile(pdfPath, pdfBytes, perm.OwnerRWGroupROtherR); err != nil {
		return "", err
	}

	zipPath := filepath.Join(rep.ReportDirectory, zipFileName(rep))
	entries := append([]Artifact{{ZipName: "report.pdf", Path: pdfPath}}, artifacts...)
	if err := writeZip(zipPath, entries); err != nil {
		return "", err
	}
	return zipPath, nil
}

func zipFileName(rep *Report) string {
	stamp := rep.CompletedAt.UTC().Format("20060102T150405Z")
	if stamp == "" {
		stamp = time.Now().UTC().Format("20060102T150405Z")
	}
	return fmt.Sprintf("%s_%s.zip", rep.Machine, stamp)
}

func writeZip(dest string, files []Artifact) error {
	f, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("create zip %s: %w", dest, err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	for _, file := range files {
		if err := addZipFile(zw, file); err != nil {
			_ = zw.Close()
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("close zip %s: %w", dest, err)
	}
	return nil
}

func addZipFile(zw *zip.Writer, file Artifact) error {
	src, err := os.Open(file.Path)
	if err != nil {
		return err
	}
	defer src.Close()

	w, err := zw.Create(file.ZipName)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, src); err != nil {
		return err
	}
	return nil
}

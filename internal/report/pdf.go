package report

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	gpdf "github.com/gpdf-dev/gpdf"
	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/pdf"
	"github.com/gpdf-dev/gpdf/template"

	"github.com/markrobsonai/machine_report/internal/config"
	"github.com/markrobsonai/machine_report/internal/version"
)

// RenderOptions controls PDF generation metadata.
type RenderOptions struct {
	Version     string
	GeneratedAt time.Time
}

// WritePDF builds a PDF for rep using cfg images and writes it under
// rep.ReportDirectory as report.pdf.
func WritePDF(rep *Report, cfg *config.Config, opts RenderOptions) (string, error) {
	data, err := RenderPDF(rep, cfg, opts)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(rep.ReportDirectory, 0o755); err != nil {
		return "", fmt.Errorf("create report directory %s: %w", rep.ReportDirectory, err)
	}
	dest := filepath.Join(rep.ReportDirectory, "report.pdf")
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		return "", fmt.Errorf("write pdf %s: %w", dest, err)
	}
	return dest, nil
}

// RenderPDF builds a PDF for the report and returns the file bytes.
func RenderPDF(rep *Report, cfg *config.Config, opts RenderOptions) ([]byte, error) {
	if rep == nil {
		return nil, fmt.Errorf("report is nil")
	}
	if cfg == nil {
		return nil, fmt.Errorf("config is nil")
	}
	if opts.Version == "" {
		opts.Version = version.String()
	}
	if opts.GeneratedAt.IsZero() {
		opts.GeneratedAt = time.Now()
	}

	logo, err := os.ReadFile(cfg.CompanyLogo)
	if err != nil {
		return nil, fmt.Errorf("read company logo: %w", err)
	}
	resultImagePath := cfg.FailImage
	if rep.Result {
		resultImagePath = cfg.PassImage
	}
	resultImg, err := os.ReadFile(resultImagePath)
	if err != nil {
		return nil, fmt.Errorf("read result image: %w", err)
	}

	doc := gpdf.NewDocument(
		gpdf.WithPageSize(gpdf.A4),
		gpdf.WithMargins(document.UniformEdges(document.Mm(16))),
		gpdf.WithMetadata(document.DocumentMetadata{
			Title:   "Machine report " + rep.Machine,
			Author:  rep.Operator,
			Creator: "machine_report " + opts.Version,
		}),
	)

	generated := opts.GeneratedAt.Format("2006-01-02 15:04:05 MST")
	pageOf := fmt.Sprintf("Page %s of %s", document.PageNumberPlaceholder, document.TotalPagesPlaceholder)

	doc.Header(func(p *template.PageBuilder) {
		p.AutoRow(func(r *template.RowBuilder) {
			r.Col(6, func(c *template.ColBuilder) {
				c.Text("machine_report "+opts.Version, template.FontSize(9),
					template.TextColor(pdf.Gray(0.35)))
			})
			r.Col(6, func(c *template.ColBuilder) {
				c.Text("Generated "+generated, template.AlignRight(), template.FontSize(9),
					template.TextColor(pdf.Gray(0.35)))
			})
		})
		p.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) {
				c.Spacer(document.Mm(1))
				c.Line(template.LineColor(pdf.Gray(0.7)))
				c.Spacer(document.Mm(4))
			})
		})
	})

	doc.Footer(func(p *template.PageBuilder) {
		p.AutoRow(func(r *template.RowBuilder) {
			r.Col(12, func(c *template.ColBuilder) {
				c.Spacer(document.Mm(2))
				c.Line(template.LineColor(pdf.Gray(0.7)))
				c.Spacer(document.Mm(2))
				c.Text(pageOf, template.AlignCenter(), template.FontSize(9),
					template.TextColor(pdf.Gray(0.35)))
			})
		})
	})

	cover := doc.AddPage()
	cover.AutoRow(func(r *template.RowBuilder) {
		r.Col(6, func(c *template.ColBuilder) {
			c.Image(logo, template.FitHeight(document.Mm(28)))
		})
		r.Col(6, func(c *template.ColBuilder) {
			c.Image(resultImg, template.FitHeight(document.Mm(28)))
			c.Text(resultLabel(rep.Result), template.AlignRight(), template.Bold(), template.FontSize(16))
		})
	})
	cover.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Spacer(document.Mm(8))
			c.Text("Machine report", template.Bold(), template.FontSize(20))
			c.Spacer(document.Mm(6))
			kv(c, "Machine", rep.Machine)
			kv(c, "Operator", rep.Operator)
			kv(c, "Recipe", rep.Recipe)
			kv(c, "Completed", rep.CompletedAt.Format(time.RFC3339))
			kv(c, "Overall result", resultLabel(rep.Result))
			kv(c, "Report directory", rep.ReportDirectory)
		})
	})

	details := doc.AddPage()
	details.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text("Tools", template.Bold(), template.FontSize(14))
			c.Spacer(document.Mm(3))
			if len(rep.Tools) == 0 {
				c.Text("No tools recorded.", template.FontSize(10), template.TextColor(pdf.Gray(0.4)))
			} else {
				for _, t := range rep.Tools {
					c.Text(fmt.Sprintf("%s — %d completed cycles", t.Name, t.CompletedCycles), template.FontSize(10))
				}
			}
			c.Spacer(document.Mm(8))
			c.Text("Process", template.Bold(), template.FontSize(14))
			c.Spacer(document.Mm(3))
		})
	})
	if len(rep.Process.Steps) > 0 {
		writeSteps(details, "Steps", rep.Process.Steps)
	}
	for _, sub := range rep.Process.SubProcesses {
		writeSteps(details, sub.Name, sub.Steps)
	}

	data, err := doc.Generate()
	if err != nil {
		return nil, fmt.Errorf("generate pdf: %w", err)
	}
	return data, nil
}

func kv(c *template.ColBuilder, label, value string) {
	c.Text(label, template.Bold(), template.FontSize(10), template.TextColor(pdf.Gray(0.35)))
	c.Text(value, template.FontSize(12))
	c.Spacer(document.Mm(3))
}

func writeSteps(page *template.PageBuilder, title string, steps []Step) {
	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(title, template.Bold(), template.FontSize(12))
			c.Spacer(document.Mm(2))
			for _, s := range steps {
				line := fmt.Sprintf("%d. [%s] %s — %s (%s, %s)",
					s.Index, resultLabel(s.Result), s.Description, s.TaskType, s.OutputType, s.CompleteAt.Format(time.RFC3339))
				if s.DataPath != "" {
					line += "  " + s.DataPath
				}
				c.Text(line, template.FontSize(10))
				c.Spacer(document.Mm(1))
			}
			c.Spacer(document.Mm(4))
		})
	})
}

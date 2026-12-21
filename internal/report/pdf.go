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
	"github.com/markrobsonai/machine_report/internal/perm"
	"github.com/markrobsonai/machine_report/internal/version"
)

// RenderOptions controls PDF generation metadata.
type RenderOptions struct {
	Version     string
	GeneratedAt time.Time
	Media       Media
}

// WritePDF builds a PDF for rep using cfg images and writes it under
// rep.ReportDirectory as report.pdf.
func WritePDF(rep *Report, cfg *config.Config, opts RenderOptions) (string, error) {
	data, err := RenderPDF(rep, cfg, opts)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(rep.ReportDirectory, perm.OwnerRWXGroupRXOtherRX); err != nil {
		return "", fmt.Errorf("create report directory %s: %w", rep.ReportDirectory, err)
	}
	dest := filepath.Join(rep.ReportDirectory, "report.pdf")
	if err := os.WriteFile(dest, data, perm.OwnerRWGroupROtherR); err != nil {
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

	page := doc.AddPage()
	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(6, func(c *template.ColBuilder) {
			c.Image(logo, template.FitHeight(document.Mm(22)))
		})
		r.Col(6, func(c *template.ColBuilder) {
			c.Image(resultImg, template.FitHeight(document.Mm(22)), template.WithAlign(document.AlignRight))
			c.Text(resultLabel(rep.Result), template.AlignRight(), template.Bold(), template.FontSize(14))
		})
	})
	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Spacer(document.Mm(4))
			c.Text("Machine report", template.Bold(), template.FontSize(16))
			c.Spacer(document.Mm(3))
			c.Table([]string{"Field", "Value"}, summaryRows(rep),
				template.ColumnWidths(32, 68),
				template.TableStripe(pdf.Gray(0.95)),
				template.WithTableCellBorder(template.Border(template.BorderColor(pdf.Gray(0.75)))),
			)
			c.Spacer(document.Mm(5))
			c.Text("Process", template.Bold(), template.FontSize(13))
			c.Spacer(document.Mm(2))
		})
	})
	if len(rep.Process.Steps) > 0 {
		writeSteps(page, "Steps", LayoutSingle, "", rep.Process.Steps, opts.Media)
	}
	for _, sub := range rep.Process.SubProcesses {
		layout := sub.Layout
		if layout == "" {
			layout = LayoutSingle
		}
		writeSteps(page, sub.Name, layout, sub.Name, sub.Steps, opts.Media)
	}

	data, err := doc.Generate()
	if err != nil {
		return nil, fmt.Errorf("generate pdf: %w", err)
	}
	return data, nil
}

func summaryRows(rep *Report) [][]string {
	sum := rep.summarizeSteps()
	steps := fmt.Sprintf("%d completed (%d passed, %d failed)", sum.Total, sum.Passed, sum.Failed)
	if sum.Retries > 0 {
		steps += fmt.Sprintf(", %d retries", sum.Retries)
	}
	rows := [][]string{
		{"Machine", rep.Machine},
		{"Operator", rep.Operator},
		{"Recipe", rep.Recipe},
		{"Completed", rep.CompletedAt.Format(time.RFC3339)},
		{"Overall result", resultLabel(rep.Result)},
		{"Report directory", rep.ReportDirectory},
		{"Steps", steps},
	}
	if len(rep.Tools) == 0 {
		rows = append(rows, []string{"Tools", "None"})
		return rows
	}
	for _, t := range rep.Tools {
		rows = append(rows, []string{"Tool " + t.Name, fmt.Sprintf("%d completed cycles", t.CompletedCycles)})
	}
	return rows
}

func writeSteps(page *template.PageBuilder, title, layout, subName string, steps []Step, media Media) {
	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(title, template.Bold(), template.FontSize(12))
			if layout == LayoutDouble {
				c.Text("Layout: double column", template.FontSize(8), template.TextColor(pdf.Gray(0.45)))
			}
			c.Spacer(document.Mm(2))
		})
	})

	imgHeight := document.Mm(55)
	cols := 1
	span := 12
	if layout == LayoutDouble {
		cols = 2
		span = 6
		imgHeight = document.Mm(40)
	}

	for i := 0; i < len(steps); i += cols {
		start := i
		page.AutoRow(func(r *template.RowBuilder) {
			for n := 0; n < cols; n++ {
				idx := start + n
				r.Col(span, func(c *template.ColBuilder) {
					if idx >= len(steps) {
						return
					}
					writeStep(c, steps[idx], media[MediaKey(subName, steps[idx].Index)], imgHeight)
				})
			}
		})
	}
	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Spacer(document.Mm(4))
		})
	})
}

func writeStep(c *template.ColBuilder, s Step, images [][]byte, imgHeight document.Value) {
	c.Text(fmt.Sprintf("%d. [%s] %s", s.Index, resultLabel(s.Result), s.Description), template.Bold(), template.FontSize(10))
	c.Text(fmt.Sprintf("%s · %s · %s", s.TaskType, s.OutputType, s.CompleteAt.Format(time.RFC3339)),
		template.FontSize(8), template.TextColor(pdf.Gray(0.4)))
	if s.Retries > 0 {
		c.Text(fmt.Sprintf("Retries: %d", s.Retries), template.FontSize(8), template.TextColor(pdf.Gray(0.4)))
	}
	if s.DataPath != "" {
		c.Text(s.DataPath, template.FontSize(8), template.TextColor(pdf.Gray(0.4)))
	}
	c.Spacer(document.Mm(2))
	for _, img := range images {
		c.Image(img, template.FitHeight(imgHeight))
		c.Spacer(document.Mm(2))
	}
}

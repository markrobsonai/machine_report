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
		gpdf.WithDefaultFont("Helvetica", 10),
		gpdf.WithMetadata(document.DocumentMetadata{
			Title:   "Machine report " + rep.Machine,
			Author:  rep.Operator,
			Creator: "machine_report " + opts.Version,
		}),
	)

	generated := formatUKDateTime(opts.GeneratedAt)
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
			c.Text("Machine Report", template.Bold(), template.FontSize(16))
			c.Spacer(document.Mm(3))
			drawDataTable(c, []string{"Field", "Value"}, summaryRows(rep))
			if len(rep.Tools) > 0 {
				c.Spacer(document.Mm(4))
				c.Text("Tools", template.Bold(), template.FontSize(13))
				c.Spacer(document.Mm(2))
				drawDataTable(c, []string{"Tool", "Completed cycles"}, toolRows(rep))
			}
			c.Spacer(document.Mm(5))
		})
	})
	if len(rep.Process.Steps) > 0 {
		writeSteps(page, "Process Steps", LayoutSingle, "", rep.Process.Steps, opts.Media)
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
		{"Machine", rep.machineLabel()},
		{"Operator", rep.Operator},
		{"Recipe", rep.recipeLabel()},
		{"Completed", formatUKDateTime(rep.CompletedAt)},
		{"Overall result", resultLabel(rep.Result)},
		{"Report directory", rep.ReportDirectory},
		{"Steps", steps},
	}
	return rows
}

func toolRows(rep *Report) [][]string {
	rows := make([][]string, 0, len(rep.Tools))
	for _, t := range rep.Tools {
		rows = append(rows, []string{t.Name, fmt.Sprintf("%d", t.CompletedCycles)})
	}
	return rows
}

func drawDataTable(c *template.ColBuilder, header []string, rows [][]string) {
	c.Box(func(inner *template.ColBuilder) {
		inner.Table(header, nil, titleRowOptions()...)
		inner.Spacer(document.Mm(1.2))
		inner.Line(
			template.LineColor(pdf.RGBHex(0xE5E7EB)),
			template.LineThickness(document.Pt(0.4)),
		)
		for i, row := range rows {
			inner.Table(row, nil, contentRowOptions()...)
			if i < len(rows)-1 {
				inner.Spacer(document.Mm(0.8))
				inner.Line(
					template.LineColor(pdf.RGBHex(0xE5E7EB)),
					template.LineThickness(document.Pt(0.4)),
				)
			}
		}
	},
		template.WithBoxBackground(pdf.RGBHex(0xFFFFFF)),
		template.WithBoxBorder(template.Border(
			template.BorderWidth(document.Pt(0.6)),
			template.BorderColor(pdf.RGBHex(0xE5E7EB)),
		)),
		template.WithBoxPadding(document.UniformEdges(document.Mm(2))),
	)
}

func titleRowOptions() []template.TableOption {
	return []template.TableOption{
		template.ColumnWidths(32, 68),
		template.TableHeaderStyle(template.TextColor(pdf.RGBHex(0x6B7280))),
		template.WithTableBackground(pdf.RGBHex(0xFFFFFF)),
	}
}

func contentRowOptions() []template.TableOption {
	return []template.TableOption{
		template.ColumnWidths(32, 68),
		template.TableHeaderStyle(template.TextColor(pdf.RGBHex(0x111827))),
		template.WithTableBackground(pdf.RGBHex(0xFFFFFF)),
	}
}

func writeSteps(page *template.PageBuilder, title, layout, subName string, steps []Step, media Media) {
	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(12, func(c *template.ColBuilder) {
			c.Text(title, template.Bold(), template.FontSize(15))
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
	c.Text(fmt.Sprintf("%s · %s · %s", s.TaskType, s.OutputType, formatUKDateTime(s.CompleteAt)),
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

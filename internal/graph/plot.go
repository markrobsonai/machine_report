package graph

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"sort"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"

	"github.com/markrobsonai/machine_report/internal/perm"
)

const (
	defaultPlotWidth  = 6 * vg.Inch
	defaultPlotHeight = 4 * vg.Inch
)

// PlotCSV reads a CSV file and writes one PNG per plot group.
// Each column becomes a line. Traces that share TraceFormat.Plot are overlaid;
// different plot values are written as separate files.
// MarkerSpacing n draws a marker on every nth sample (0 and 1 mean every point).
func PlotCSV(csvPath, destDir string, formats []TraceFormat) ([]string, error) {
	series, err := ReadCSV(csvPath)
	if err != nil {
		return nil, err
	}
	base := stringsTrimExt(filepath.Base(csvPath))
	return PlotSeries(series, formats, destDir, base)
}

// PlotSeries draws series according to formats and writes PNG files into destDir.
// Returned paths are the files that were written, one per distinct plot group.
func PlotSeries(series []Series, formats []TraceFormat, destDir, namePrefix string) ([]string, error) {
	if len(series) == 0 {
		return nil, fmt.Errorf("no series to plot")
	}
	if namePrefix == "" {
		namePrefix = "graph"
	}
	if err := os.MkdirAll(destDir, perm.OwnerRWXGroupRXOtherRX); err != nil {
		return nil, fmt.Errorf("create report directory %s: %w", destDir, err)
	}

	groups := groupByPlot(series, formats)
	ids := make([]int, 0, len(groups))
	for id := range groups {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	out := make([]string, 0, len(ids))
	for _, id := range ids {
		path := filepath.Join(destDir, fmt.Sprintf("%s_plot_%d.png", namePrefix, id))
		if err := writePlot(groups[id], path); err != nil {
			return out, err
		}
		out = append(out, path)
	}
	return out, nil
}

type plottedSeries struct {
	Series Series
	Format TraceFormat
}

func groupByPlot(series []Series, formats []TraceFormat) map[int][]plottedSeries {
	groups := make(map[int][]plottedSeries)
	for i, s := range series {
		f := formatForColumn(i, formats)
		groups[f.Plot] = append(groups[f.Plot], plottedSeries{Series: s, Format: f})
	}
	return groups
}

func writePlot(traces []plottedSeries, dest string) error {
	p := plot.New()
	p.X.Label.Text = "Sample"
	p.Y.Label.Text = "Value"
	p.Add(plotter.NewGrid())

	for _, t := range traces {
		pts := seriesPoints(t.Series.Values)
		if len(pts) == 0 {
			return fmt.Errorf("series %q has no points", t.Series.Name)
		}

		col, err := parseHexColor(t.Format.Color)
		if err != nil {
			return fmt.Errorf("series %q: %w", t.Series.Name, err)
		}

		line, err := plotter.NewLine(pts)
		if err != nil {
			return fmt.Errorf("series %q: %w", t.Series.Name, err)
		}
		line.LineStyle.Color = col
		line.LineStyle.Width = vg.Points(float64(t.Format.LineThickness))
		p.Add(line)
		p.Legend.Add(t.Series.Name, line)

		if err := addMarkers(p, pts, t.Format, col); err != nil {
			return fmt.Errorf("series %q: %w", t.Series.Name, err)
		}
	}

	if err := p.Save(defaultPlotWidth, defaultPlotHeight, dest); err != nil {
		return fmt.Errorf("save plot %s: %w", dest, err)
	}
	return nil
}

func addMarkers(p *plot.Plot, pts plotter.XYs, format TraceFormat, col color.Color) error {
	shape := markerShape(format.Markers)
	if shape == nil {
		return nil
	}
	spaced := spacedPoints(pts, markerStride(format.MarkerSpacing))
	sc, err := plotter.NewScatter(spaced)
	if err != nil {
		return err
	}
	sc.GlyphStyle.Color = col
	sc.GlyphStyle.Radius = vg.Points(3)
	sc.GlyphStyle.Shape = shape
	p.Add(sc)
	return nil
}

func seriesPoints(values []float64) plotter.XYs {
	pts := make(plotter.XYs, len(values))
	for i, y := range values {
		pts[i].X = float64(i)
		pts[i].Y = y
	}
	return pts
}

func spacedPoints(pts plotter.XYs, stride int) plotter.XYs {
	if stride < 1 {
		stride = 1
	}
	out := make(plotter.XYs, 0, (len(pts)+stride-1)/stride)
	for i := 0; i < len(pts); i += stride {
		out = append(out, pts[i])
	}
	return out
}

func markerShape(m Marker) draw.GlyphDrawer {
	switch m {
	case MarkerTriangle:
		return draw.TriangleGlyph{}
	case MarkerCircle:
		return draw.CircleGlyph{}
	case MarkerSquare:
		return draw.SquareGlyph{}
	case MarkerX:
		return xGlyph{}
	default:
		return nil
	}
}

func stringsTrimExt(name string) string {
	ext := filepath.Ext(name)
	if ext == "" {
		return name
	}
	return name[:len(name)-len(ext)]
}

// xGlyph draws an X marker.
type xGlyph struct{}

func (xGlyph) DrawGlyph(c *draw.Canvas, sty draw.GlyphStyle, pt vg.Point) {
	c.SetLineStyle(draw.LineStyle{Color: sty.Color, Width: vg.Points(1)})
	r := sty.Radius
	var p vg.Path
	p.Move(vg.Point{X: pt.X - r, Y: pt.Y - r})
	p.Line(vg.Point{X: pt.X + r, Y: pt.Y + r})
	c.Stroke(p)
	p = vg.Path{}
	p.Move(vg.Point{X: pt.X - r, Y: pt.Y + r})
	p.Line(vg.Point{X: pt.X + r, Y: pt.Y - r})
	c.Stroke(p)
}

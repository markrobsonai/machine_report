package graph

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

// Marker is a point marker drawn on a graph trace.
type Marker string

const (
	MarkerNone     Marker = "none"
	MarkerTriangle Marker = "triangle"
	MarkerCircle   Marker = "circle"
	MarkerSquare   Marker = "square"
	MarkerX        Marker = "x"
)

// TraceFormat describes how one CSV column is drawn.
// JSON tags match the machine-output schema graph format objects.
type TraceFormat struct {
	Plot          int    `json:"plot"`
	Color         string `json:"color"`
	LineThickness int    `json:"line_thickness"`
	Markers       Marker `json:"markers"`
	MarkerSpacing int    `json:"marker_spacing"`
}

func parseHexColor(s string) (color.Color, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return nil, fmt.Errorf("invalid hex color %q", s)
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid hex color %q: %w", s, err)
	}
	return color.RGBA{
		R: uint8(n >> 16),
		G: uint8(n >> 8),
		B: uint8(n),
		A: 255,
	}, nil
}

var defaultColors = []string{
	"#1F77B4",
	"#FF7F0E",
	"#2CA02C",
	"#D62728",
	"#9467BD",
	"#8C564B",
	"#E377C2",
	"#7F7F7F",
	"#BCBD22",
	"#17BECF",
}

func formatForColumn(i int, formats []TraceFormat) TraceFormat {
	if i < len(formats) {
		f := formats[i]
		if f.LineThickness < 1 {
			f.LineThickness = 1
		}
		if f.Color == "" {
			f.Color = defaultColors[i%len(defaultColors)]
		}
		if f.Markers == "" {
			f.Markers = MarkerNone
		}
		return f
	}
	return TraceFormat{
		Plot:          0,
		Color:         defaultColors[i%len(defaultColors)],
		LineThickness: 1,
		Markers:       MarkerNone,
		MarkerSpacing: 0,
	}
}

// markerStride is the number of samples between markers.
// Values less than 1 mean a marker on every point.
func markerStride(spacing int) int {
	if spacing < 1 {
		return 1
	}
	return spacing
}

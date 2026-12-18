package graph

import (
	"strings"
	"testing"
)

func TestReadCSVReaderColumns(t *testing.T) {
	const csvData = "force,position\n1.5,10\n2.0,20\n2.5,30\n"
	series, err := ReadCSVReader(strings.NewReader(csvData))
	if err != nil {
		t.Fatal(err)
	}
	if len(series) != 2 {
		t.Fatalf("got %d series, want 2", len(series))
	}
	if series[0].Name != "force" || series[1].Name != "position" {
		t.Fatalf("names = %q, %q", series[0].Name, series[1].Name)
	}
	want := [][]float64{{1.5, 2.0, 2.5}, {10, 20, 30}}
	for i := range want {
		if len(series[i].Values) != len(want[i]) {
			t.Fatalf("series %d len = %d, want %d", i, len(series[i].Values), len(want[i]))
		}
		for j, v := range want[i] {
			if series[i].Values[j] != v {
				t.Fatalf("series %d value %d = %v, want %v", i, j, series[i].Values[j], v)
			}
		}
	}
}

func TestReadCSVReaderNoHeader(t *testing.T) {
	series, err := ReadCSVReader(strings.NewReader("1,2\n3,4\n"))
	if err != nil {
		t.Fatal(err)
	}
	if series[0].Name != "column_1" || series[1].Name != "column_2" {
		t.Fatalf("unexpected names %#v %#v", series[0].Name, series[1].Name)
	}
}

func TestSpacedPoints(t *testing.T) {
	pts := seriesPoints([]float64{0, 1, 2, 3, 4, 5, 6})
	got := spacedPoints(pts, 3)
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	for i, x := range []float64{0, 3, 6} {
		if got[i].X != x {
			t.Fatalf("point %d x = %v, want %v", i, got[i].X, x)
		}
	}
}

func TestGroupByPlot(t *testing.T) {
	series := []Series{
		{Name: "a", Values: []float64{1}},
		{Name: "b", Values: []float64{2}},
		{Name: "c", Values: []float64{3}},
	}
	formats := []TraceFormat{
		{Plot: 0, Color: "#000000", LineThickness: 1, Markers: MarkerNone},
		{Plot: 1, Color: "#111111", LineThickness: 1, Markers: MarkerNone},
		{Plot: 0, Color: "#222222", LineThickness: 1, Markers: MarkerNone},
	}
	groups := groupByPlot(series, formats)
	if len(groups[0]) != 2 || len(groups[1]) != 1 {
		t.Fatalf("group sizes: 0=%d 1=%d", len(groups[0]), len(groups[1]))
	}
	if groups[0][0].Series.Name != "a" || groups[0][1].Series.Name != "c" {
		t.Fatalf("overlay names = %s, %s", groups[0][0].Series.Name, groups[0][1].Series.Name)
	}
}

func TestParseHexColor(t *testing.T) {
	c, err := parseHexColor("#1F77B4")
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, a := c.RGBA()
	if r>>8 != 0x1F || g>>8 != 0x77 || b>>8 != 0xB4 || a>>8 != 0xFF {
		t.Fatalf("got rgba %d %d %d %d", r>>8, g>>8, b>>8, a>>8)
	}
}

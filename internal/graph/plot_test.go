package graph

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/markrobsonai/machine_report/internal/perm"
)

func TestPlotCSVOverlayAndSeparate(t *testing.T) {
	dir := t.TempDir()
	csvPath := filepath.Join(dir, "press_trace.csv")
	data := "force,limit,position\n1,2,10\n2,2,20\n3,2,30\n4,2,40\n5,2,50\n6,2,60\n"
	if err := os.WriteFile(csvPath, []byte(data), perm.OwnerRWGroupROtherR); err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(dir, "out")
	formats := []TraceFormat{
		{Plot: 0, Color: "#1F77B4", LineThickness: 2, Markers: MarkerCircle, MarkerSpacing: 2},
		{Plot: 0, Color: "#D62728", LineThickness: 1, Markers: MarkerNone, MarkerSpacing: 0},
		{Plot: 1, Color: "#2CA02C", LineThickness: 2, Markers: MarkerX, MarkerSpacing: 3},
	}
	files, err := PlotCSV(csvPath, outDir, formats)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("wrote %d files, want 2: %v", len(files), files)
	}
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() == 0 {
			t.Fatalf("empty plot file %s", f)
		}
	}
}

package graph

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// Series is one CSV column plotted as a line against row index.
type Series struct {
	Name   string
	Values []float64
}

// ReadCSV opens a CSV file and returns each column as a series.
// The first row is treated as a header when it contains a non-numeric cell.
// X values for plotting are the 0-based row index of each sample.
func ReadCSV(path string) ([]Series, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open csv %s: %w", path, err)
	}
	defer f.Close()
	return ReadCSVReader(f)
}

// ReadCSVReader reads columns from r the same way as ReadCSV.
func ReadCSVReader(r io.Reader) ([]Series, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.ReuseRecord = false

	rows, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read csv: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("csv has no rows")
	}

	start := 0
	headers := headerNames(rows[0])
	if looksLikeHeader(rows[0]) {
		start = 1
		if len(rows) == 1 {
			return nil, fmt.Errorf("csv has a header but no data rows")
		}
	} else {
		headers = defaultHeaders(len(rows[0]))
	}

	nCol := len(headers)
	series := make([]Series, nCol)
	for i := range series {
		series[i].Name = headers[i]
		series[i].Values = make([]float64, 0, len(rows)-start)
	}

	for rowIdx := start; rowIdx < len(rows); rowIdx++ {
		row := rows[rowIdx]
		if isBlankRow(row) {
			continue
		}
		if len(row) != nCol {
			return nil, fmt.Errorf("csv row %d has %d columns, expected %d", rowIdx+1, len(row), nCol)
		}
		for col := 0; col < nCol; col++ {
			cell := strings.TrimSpace(row[col])
			if cell == "" {
				return nil, fmt.Errorf("csv row %d column %d is empty", rowIdx+1, col+1)
			}
			v, err := strconv.ParseFloat(cell, 64)
			if err != nil {
				return nil, fmt.Errorf("csv row %d column %d: %w", rowIdx+1, col+1, err)
			}
			series[col].Values = append(series[col].Values, v)
		}
	}

	if len(series[0].Values) == 0 {
		return nil, fmt.Errorf("csv has no numeric data rows")
	}
	return series, nil
}

func headerNames(row []string) []string {
	names := make([]string, len(row))
	for i, cell := range row {
		cell = strings.TrimSpace(cell)
		if i == 0 {
		  // strip invisible BOM charater from file start (e.g. Excel csv)
			cell = strings.TrimPrefix(cell, "\ufeff")
		}
		if cell == "" {
			cell = fmt.Sprintf("column_%d", i+1)
		}
		names[i] = cell
	}
	return names
}

func defaultHeaders(n int) []string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("column_%d", i+1)
	}
	return names
}

func looksLikeHeader(row []string) bool {
	if len(row) == 0 {
		return false
	}
	for i, cell := range row {
		cell = strings.TrimSpace(cell)
		if i == 0 {
			cell = strings.TrimPrefix(cell, "\ufeff")
		}
		if cell == "" {
			return true
		}
		if _, err := strconv.ParseFloat(cell, 64); err != nil {
			return true
		}
	}
	return false
}

func isBlankRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

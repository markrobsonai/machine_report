package report

import (
	"testing"
	"time"
)

func TestFormatUKDateTimeWinter(t *testing.T) {
	got := formatUKDateTime(time.Date(2026, 12, 18, 21, 9, 0, 0, time.UTC))
	want := "Date: 2026-12-18 Time: 21.09.00"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFormatUKDateTimeSummerBST(t *testing.T) {
	got := formatUKDateTime(time.Date(2026, 7, 18, 21, 9, 0, 0, time.UTC))
	want := "Date: 2026-07-18 Time: 22.09.00"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

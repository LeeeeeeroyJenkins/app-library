package repository

import (
	"testing"
	"time"
)

func TestFormatDueDate(t *testing.T) {
	t.Parallel()
	ts := time.Date(2026, 3, 15, 14, 30, 0, 0, time.UTC)
	if got := FormatDueDate(ts); got != "15.03.2026 14:30" {
		t.Fatalf("FormatDueDate() = %q", got)
	}
}

func TestFormatFineRub(t *testing.T) {
	t.Parallel()
	tests := []struct {
		cents int64
		want  string
	}{
		{0, "0.00"},
		{5000, "50.00"},
		{12550, "125.50"},
	}
	for _, tt := range tests {
		if got := FormatFineRub(tt.cents); got != tt.want {
			t.Fatalf("FormatFineRub(%d) = %q, want %q", tt.cents, got, tt.want)
		}
	}
}

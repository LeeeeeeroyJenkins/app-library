package notifier

import "testing"

func TestFormatDays(t *testing.T) {
	t.Parallel()
	tests := []struct {
		days int
		want string
	}{
		{1, "1 день"},
		{2, "2 дня"},
		{3, "3 дня"},
		{4, "4 дня"},
		{5, "5 дней"},
		{11, "11 дней"},
	}
	for _, tt := range tests {
		if got := formatDays(tt.days); got != tt.want {
			t.Fatalf("formatDays(%d) = %q, want %q", tt.days, got, tt.want)
		}
	}
}

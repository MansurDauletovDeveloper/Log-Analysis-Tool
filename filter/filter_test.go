package filter

import (
	"testing"
	"time"

	"loganalyzer/parser"
)

func TestTimeFilter(t *testing.T) {
	now := time.Now()
	from := now.Add(-1 * time.Hour)
	to := now.Add(1 * time.Hour)

	filter := NewTimeFilter(&from, &to)

	tests := []struct {
		name  string
		entry *parser.LogEntry
		want  bool
	}{
		{
			name:  "within range",
			entry: &parser.LogEntry{Timestamp: now},
			want:  true,
		},
		{
			name:  "before range",
			entry: &parser.LogEntry{Timestamp: now.Add(-2 * time.Hour)},
			want:  false,
		},
		{
			name:  "after range",
			entry: &parser.LogEntry{Timestamp: now.Add(2 * time.Hour)},
			want:  false,
		},
		{
			name:  "zero timestamp - passthrough",
			entry: &parser.LogEntry{},
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filter.Match(tt.entry); got != tt.want {
				t.Errorf("Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLevelFilter(t *testing.T) {
	tests := []struct {
		name     string
		levels   []string
		minLevel string
		entry    *parser.LogEntry
		want     bool
	}{
		{
			name:   "specific level - match",
			levels: []string{"error", "fatal"},
			entry:  &parser.LogEntry{Level: "error"},
			want:   true,
		},
		{
			name:   "specific level - no match",
			levels: []string{"error", "fatal"},
			entry:  &parser.LogEntry{Level: "info"},
			want:   false,
		},
		{
			name:     "min level - match",
			minLevel: "warn",
			entry:    &parser.LogEntry{Level: "error"},
			want:     true,
		},
		{
			name:     "min level - no match",
			minLevel: "warn",
			entry:    &parser.LogEntry{Level: "info"},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := NewLevelFilter(tt.levels, tt.minLevel)
			if got := filter.Match(tt.entry); got != tt.want {
				t.Errorf("Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatusFilter(t *testing.T) {
	tests := []struct {
		name       string
		codes      []int
		minCode    int
		maxCode    int
		errorsOnly bool
		entry      *parser.LogEntry
		want       bool
	}{
		{
			name:  "specific codes - match",
			codes: []int{200, 201, 204},
			entry: &parser.LogEntry{StatusCode: 200},
			want:  true,
		},
		{
			name:  "specific codes - no match",
			codes: []int{200, 201, 204},
			entry: &parser.LogEntry{StatusCode: 404},
			want:  false,
		},
		{
			name:    "range - match",
			minCode: 400,
			maxCode: 499,
			entry:   &parser.LogEntry{StatusCode: 404},
			want:    true,
		},
		{
			name:    "range - no match",
			minCode: 400,
			maxCode: 499,
			entry:   &parser.LogEntry{StatusCode: 200},
			want:    false,
		},
		{
			name:       "errors only - 4xx",
			errorsOnly: true,
			entry:      &parser.LogEntry{StatusCode: 404},
			want:       true,
		},
		{
			name:       "errors only - 5xx",
			errorsOnly: true,
			entry:      &parser.LogEntry{StatusCode: 500},
			want:       true,
		},
		{
			name:       "errors only - 2xx",
			errorsOnly: true,
			entry:      &parser.LogEntry{StatusCode: 200},
			want:       false,
		},
		{
			name:  "no status code - passthrough",
			codes: []int{200},
			entry: &parser.LogEntry{StatusCode: 0},
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := NewStatusFilter(tt.codes, tt.minCode, tt.maxCode, tt.errorsOnly)
			if got := filter.Match(tt.entry); got != tt.want {
				t.Errorf("Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCombinedFilter(t *testing.T) {
	now := time.Now()
	from := now.Add(-1 * time.Hour)

	f := NewFilter()
	f.TimeFilter = NewTimeFilter(&from, nil)
	f.LevelFilter = NewLevelFilter(nil, "warn")
	f.StatusFilter = NewStatusFilter(nil, 0, 0, true)

	tests := []struct {
		name  string
		entry *parser.LogEntry
		want  bool
	}{
		{
			name: "all filters pass",
			entry: &parser.LogEntry{
				Timestamp:  now,
				Level:      "error",
				StatusCode: 500,
			},
			want: true,
		},
		{
			name: "time filter fails",
			entry: &parser.LogEntry{
				Timestamp:  now.Add(-2 * time.Hour),
				Level:      "error",
				StatusCode: 500,
			},
			want: false,
		},
		{
			name: "level filter fails",
			entry: &parser.LogEntry{
				Timestamp:  now,
				Level:      "debug",
				StatusCode: 500,
			},
			want: false,
		},
		{
			name: "status filter fails",
			entry: &parser.LogEntry{
				Timestamp:  now,
				Level:      "error",
				StatusCode: 200,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := f.Match(tt.entry); got != tt.want {
				t.Errorf("Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

package search

import (
	"testing"

	"loganalyzer/parser"
)

func TestSearcher_Match(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		opts    SearchOptions
		entry   *parser.LogEntry
		want    bool
	}{
		{
			name:    "simple match",
			pattern: "error",
			opts:    SearchOptions{Pattern: "error"},
			entry:   &parser.LogEntry{Message: "An error occurred", Raw: "An error occurred"},
			want:    true,
		},
		{
			name:    "no match",
			pattern: "error",
			opts:    SearchOptions{Pattern: "error"},
			entry:   &parser.LogEntry{Message: "All good", Raw: "All good"},
			want:    false,
		},
		{
			name:    "case insensitive",
			pattern: "ERROR",
			opts:    SearchOptions{Pattern: "ERROR", IgnoreCase: true},
			entry:   &parser.LogEntry{Message: "An error occurred", Raw: "An error occurred"},
			want:    true,
		},
		{
			name:    "regex pattern",
			pattern: "error|warning",
			opts:    SearchOptions{Pattern: "error|warning"},
			entry:   &parser.LogEntry{Message: "A warning was issued", Raw: "A warning was issued"},
			want:    true,
		},
		{
			name:    "inverted match",
			pattern: "error",
			opts:    SearchOptions{Pattern: "error", InvertMatch: true},
			entry:   &parser.LogEntry{Message: "All good", Raw: "All good"},
			want:    true,
		},
		{
			name:    "field search - IP",
			pattern: "192\\.168\\.1\\.\\d+",
			opts:    SearchOptions{Pattern: "192\\.168\\.1\\.\\d+", Fields: []string{"ip"}},
			entry:   &parser.LogEntry{IP: "192.168.1.100", Message: "Request from user"},
			want:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := NewSearcher(tt.opts)
			if err != nil {
				t.Fatalf("NewSearcher() error = %v", err)
			}

			if got := s.Match(tt.entry); got != tt.want {
				t.Errorf("Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSearcher_HighlightMatches(t *testing.T) {
	s, _ := NewSearcher(SearchOptions{Pattern: "error"})
	
	text := "An error occurred in the error handler"
	result := s.HighlightMatches(text, "[", "]")
	
	expected := "An [error] occurred in the [error] handler"
	if result != expected {
		t.Errorf("HighlightMatches() = %v, want %v", result, expected)
	}
}

func TestMultiSearcher_Match(t *testing.T) {
	tests := []struct {
		name     string
		patterns []string
		matchAll bool
		entry    *parser.LogEntry
		want     bool
	}{
		{
			name:     "OR - one match",
			patterns: []string{"error", "warning"},
			matchAll: false,
			entry:    &parser.LogEntry{Message: "An error occurred", Raw: "An error occurred"},
			want:     true,
		},
		{
			name:     "OR - no match",
			patterns: []string{"error", "warning"},
			matchAll: false,
			entry:    &parser.LogEntry{Message: "All good", Raw: "All good"},
			want:     false,
		},
		{
			name:     "AND - all match",
			patterns: []string{"error", "database"},
			matchAll: true,
			entry:    &parser.LogEntry{Message: "Database error occurred", Raw: "Database error occurred"},
			want:     true,
		},
		{
			name:     "AND - partial match",
			patterns: []string{"error", "database"},
			matchAll: true,
			entry:    &parser.LogEntry{Message: "An error occurred", Raw: "An error occurred"},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ms, err := NewMultiSearcher(tt.patterns, tt.matchAll, SearchOptions{})
			if err != nil {
				t.Fatalf("NewMultiSearcher() error = %v", err)
			}

			if got := ms.Match(tt.entry); got != tt.want {
				t.Errorf("Match() = %v, want %v", got, tt.want)
			}
		})
	}
}

package parser

import (
	"testing"
	"time"
)

func TestNginxParser(t *testing.T) {
	parser := NewNginxParser()
	
	tests := []struct {
		name     string
		line     string
		wantIP   string
		wantCode int
		wantPath string
	}{
		{
			name:     "basic nginx log",
			line:     `192.168.1.100 - - [04/Dec/2025:10:15:30 +0000] "GET /api/users HTTP/1.1" 200 1234 "-" "Mozilla/5.0"`,
			wantIP:   "192.168.1.100",
			wantCode: 200,
			wantPath: "/api/users",
		},
		{
			name:     "error status",
			line:     `10.0.0.1 - admin [04/Dec/2025:10:15:30 +0000] "POST /login HTTP/1.1" 401 89 "http://example.com" "curl/7.68.0"`,
			wantIP:   "10.0.0.1",
			wantCode: 401,
			wantPath: "/login",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := parser.Parse(tt.line)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if entry.IP != tt.wantIP {
				t.Errorf("IP = %v, want %v", entry.IP, tt.wantIP)
			}
			if entry.StatusCode != tt.wantCode {
				t.Errorf("StatusCode = %v, want %v", entry.StatusCode, tt.wantCode)
			}
			if entry.Path != tt.wantPath {
				t.Errorf("Path = %v, want %v", entry.Path, tt.wantPath)
			}
		})
	}
}

func TestJSONParser(t *testing.T) {
	parser := NewJSONParser()

	line := `{"timestamp":"2025-12-04T10:15:30Z","level":"error","message":"Database connection failed","service":"api"}`
	
	entry, err := parser.Parse(line)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if entry.Level != "error" {
		t.Errorf("Level = %v, want error", entry.Level)
	}
	if entry.Message != "Database connection failed" {
		t.Errorf("Message = %v, want 'Database connection failed'", entry.Message)
	}
	if entry.Source != "api" {
		t.Errorf("Source = %v, want api", entry.Source)
	}

	expectedTime, _ := time.Parse(time.RFC3339, "2025-12-04T10:15:30Z")
	if !entry.Timestamp.Equal(expectedTime) {
		t.Errorf("Timestamp = %v, want %v", entry.Timestamp, expectedTime)
	}
}

func TestSyslogParser(t *testing.T) {
	parser := NewSyslogParser()

	tests := []struct {
		name     string
		line     string
		wantHost string
		wantSrc  string
	}{
		{
			name:     "RFC 3164",
			line:     "Dec  4 10:15:30 server1 sshd[12345]: Accepted publickey for admin from 192.168.1.100",
			wantHost: "server1",
			wantSrc:  "sshd",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := parser.Parse(tt.line)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if entry.Host != tt.wantHost {
				t.Errorf("Host = %v, want %v", entry.Host, tt.wantHost)
			}
			if entry.Source != tt.wantSrc {
				t.Errorf("Source = %v, want %v", entry.Source, tt.wantSrc)
			}
		})
	}
}

func TestAutoParser(t *testing.T) {
	parser := NewAutoParser()

	tests := []struct {
		name       string
		line       string
		wantFormat string
	}{
		{
			name:       "JSON",
			line:       `{"level":"info","message":"test"}`,
			wantFormat: "json",
		},
		{
			name:       "Nginx",
			line:       `192.168.1.1 - - [04/Dec/2025:10:15:30 +0000] "GET / HTTP/1.1" 200 1234 "-" "Mozilla/5.0"`,
			wantFormat: "nginx",
		},
		{
			name:       "Unknown",
			line:       "Some random text that doesn't match any format",
			wantFormat: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := parser.Parse(tt.line)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if entry.Format != tt.wantFormat {
				t.Errorf("Format = %v, want %v", entry.Format, tt.wantFormat)
			}
		})
	}
}

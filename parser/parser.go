package parser

import (
	"time"
)

// LogEntry представляет единичную запись лога
type LogEntry struct {
	Timestamp   time.Time              `json:"timestamp"`
	Level       string                 `json:"level,omitempty"`
	Message     string                 `json:"message"`
	Source      string                 `json:"source,omitempty"`
	Host        string                 `json:"host,omitempty"`
	Method      string                 `json:"method,omitempty"`
	Path        string                 `json:"path,omitempty"`
	StatusCode  int                    `json:"status_code,omitempty"`
	BytesSent   int64                  `json:"bytes_sent,omitempty"`
	UserAgent   string                 `json:"user_agent,omitempty"`
	IP          string                 `json:"ip,omitempty"`
	Referer     string                 `json:"referer,omitempty"`
	Raw         string                 `json:"raw"`
	Format      string                 `json:"format"`
	Extra       map[string]interface{} `json:"extra,omitempty"`
	LineNumber  int                    `json:"line_number"`
}

// Parser интерфейс для парсеров различных форматов логов
type Parser interface {
	Parse(line string) (*LogEntry, error)
	Name() string
}

// FormatType тип формата логов
type FormatType string

const (
	FormatNginx  FormatType = "nginx"
	FormatApache FormatType = "apache"
	FormatSyslog FormatType = "syslog"
	FormatJSON   FormatType = "json"
	FormatAuto   FormatType = "auto"
)

// GetParser возвращает парсер для указанного формата
func GetParser(format FormatType) Parser {
	switch format {
	case FormatNginx:
		return NewNginxParser()
	case FormatApache:
		return NewApacheParser()
	case FormatSyslog:
		return NewSyslogParser()
	case FormatJSON:
		return NewJSONParser()
	default:
		return NewAutoParser()
	}
}

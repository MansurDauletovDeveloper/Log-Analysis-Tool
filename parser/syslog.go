package parser

import (
	"regexp"
	"time"
)

// SyslogParser парсер для формата syslog (RFC 3164 и RFC 5424)
type SyslogParser struct {
	rfc3164Pattern *regexp.Regexp
	rfc5424Pattern *regexp.Regexp
}

// NewSyslogParser создает новый парсер syslog
func NewSyslogParser() *SyslogParser {
	// RFC 3164: Dec 10 13:55:36 hostname process[pid]: message
	rfc3164 := regexp.MustCompile(`^(\w{3}\s+\d{1,2}\s+\d{2}:\d{2}:\d{2})\s+(\S+)\s+([^\[:\s]+)(?:\[(\d+)\])?:\s*(.*)$`)
	
	// RFC 5424: <pri>version timestamp hostname app-name procid msgid structured-data msg
	rfc5424 := regexp.MustCompile(`^<(\d+)>(\d+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(?:\[([^\]]*)\]|-)\s*(.*)$`)
	
	return &SyslogParser{
		rfc3164Pattern: rfc3164,
		rfc5424Pattern: rfc5424,
	}
}

func (p *SyslogParser) Name() string {
	return "syslog"
}

func (p *SyslogParser) Parse(line string) (*LogEntry, error) {
	// Сначала пробуем RFC 5424
	if entry := p.parseRFC5424(line); entry != nil {
		return entry, nil
	}
	
	// Затем RFC 3164
	if entry := p.parseRFC3164(line); entry != nil {
		return entry, nil
	}
	
	return nil, ErrParseError
}

func (p *SyslogParser) parseRFC3164(line string) *LogEntry {
	matches := p.rfc3164Pattern.FindStringSubmatch(line)
	if matches == nil {
		return nil
	}

	entry := &LogEntry{
		Raw:    line,
		Format: p.Name(),
		Extra:  make(map[string]interface{}),
	}

	// Парсинг времени (добавляем текущий год)
	currentYear := time.Now().Year()
	timestampStr := matches[1]
	timestamp, err := time.Parse("Jan  2 15:04:05", timestampStr)
	if err != nil {
		timestamp, err = time.Parse("Jan 2 15:04:05", timestampStr)
	}
	if err == nil {
		entry.Timestamp = timestamp.AddDate(currentYear, 0, 0)
	}

	entry.Host = matches[2]
	entry.Source = matches[3]
	
	if matches[4] != "" {
		entry.Extra["pid"] = matches[4]
	}
	
	entry.Message = matches[5]
	entry.Level = extractSyslogLevel(entry.Message)

	return entry
}

func (p *SyslogParser) parseRFC5424(line string) *LogEntry {
	matches := p.rfc5424Pattern.FindStringSubmatch(line)
	if matches == nil {
		return nil
	}

	entry := &LogEntry{
		Raw:    line,
		Format: p.Name(),
		Extra:  make(map[string]interface{}),
	}

	entry.Extra["priority"] = matches[1]
	entry.Extra["version"] = matches[2]

	// Парсинг времени RFC 3339
	timestamp, err := time.Parse(time.RFC3339, matches[3])
	if err == nil {
		entry.Timestamp = timestamp
	}

	entry.Host = matches[4]
	entry.Source = matches[5]
	
	if matches[6] != "-" {
		entry.Extra["procid"] = matches[6]
	}
	if matches[7] != "-" {
		entry.Extra["msgid"] = matches[7]
	}
	if matches[8] != "" {
		entry.Extra["structured_data"] = matches[8]
	}
	
	entry.Message = matches[9]
	entry.Level = extractSyslogLevel(entry.Message)

	return entry
}

func extractSyslogLevel(message string) string {
	levelPatterns := map[string]*regexp.Regexp{
		"error":   regexp.MustCompile(`(?i)\b(error|err|fatal|crit|critical)\b`),
		"warning": regexp.MustCompile(`(?i)\b(warn|warning)\b`),
		"info":    regexp.MustCompile(`(?i)\b(info|notice)\b`),
		"debug":   regexp.MustCompile(`(?i)\b(debug|trace)\b`),
	}

	for level, pattern := range levelPatterns {
		if pattern.MatchString(message) {
			return level
		}
	}
	return ""
}

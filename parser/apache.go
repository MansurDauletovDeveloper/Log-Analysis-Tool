package parser

import (
	"regexp"
	"strconv"
	"time"
)

// ApacheParser парсер для формата Apache combined
type ApacheParser struct {
	pattern *regexp.Regexp
}

// NewApacheParser создает новый парсер Apache
func NewApacheParser() *ApacheParser {
	// Формат: LogFormat "%h %l %u %t \"%r\" %>s %b \"%{Referer}i\" \"%{User-Agent}i\"" combined
	pattern := regexp.MustCompile(`^(\S+)\s+(\S+)\s+(\S+)\s+\[([^\]]+)\]\s+"([^"]+)"\s+(\d+)\s+(\S+)\s+"([^"]*)"\s+"([^"]*)"`)
	return &ApacheParser{pattern: pattern}
}

func (p *ApacheParser) Name() string {
	return "apache"
}

func (p *ApacheParser) Parse(line string) (*LogEntry, error) {
	matches := p.pattern.FindStringSubmatch(line)
	if matches == nil {
		return nil, ErrParseError
	}

	entry := &LogEntry{
		Raw:    line,
		Format: p.Name(),
		Extra:  make(map[string]interface{}),
	}

	entry.IP = matches[1]
	entry.Extra["ident"] = matches[2]
	entry.Extra["auth_user"] = matches[3]

	// Парсинг времени: 10/Dec/2024:13:55:36 +0000
	timestamp, err := time.Parse("02/Jan/2006:15:04:05 -0700", matches[4])
	if err == nil {
		entry.Timestamp = timestamp
	}

	// Парсинг запроса
	request := matches[5]
	requestPattern := regexp.MustCompile(`^(\S+)\s+(\S+)\s*(\S*)`)
	reqMatches := requestPattern.FindStringSubmatch(request)
	if reqMatches != nil {
		entry.Method = reqMatches[1]
		entry.Path = reqMatches[2]
		entry.Extra["protocol"] = reqMatches[3]
	}

	entry.StatusCode, _ = strconv.Atoi(matches[6])
	
	// bytes может быть "-"
	if matches[7] != "-" {
		entry.BytesSent, _ = strconv.ParseInt(matches[7], 10, 64)
	}
	
	entry.Referer = matches[8]
	entry.UserAgent = matches[9]
	entry.Message = request

	return entry, nil
}

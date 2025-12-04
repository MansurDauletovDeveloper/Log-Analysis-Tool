package parser

import (
	"regexp"
	"strconv"
	"time"
)

// NginxParser парсер для формата nginx combined
type NginxParser struct {
	pattern *regexp.Regexp
}

// NewNginxParser создает новый парсер nginx
func NewNginxParser() *NginxParser {
	// Формат: $remote_addr - $remote_user [$time_local] "$request" $status $body_bytes_sent "$http_referer" "$http_user_agent"
	pattern := regexp.MustCompile(`^(\S+)\s+-\s+(\S+)\s+\[([^\]]+)\]\s+"([^"]+)"\s+(\d+)\s+(\d+)\s+"([^"]*)"\s+"([^"]*)"`)
	return &NginxParser{pattern: pattern}
}

func (p *NginxParser) Name() string {
	return "nginx"
}

func (p *NginxParser) Parse(line string) (*LogEntry, error) {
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
	entry.Extra["remote_user"] = matches[2]

	// Парсинг времени: 10/Dec/2024:13:55:36 +0000
	timestamp, err := time.Parse("02/Jan/2006:15:04:05 -0700", matches[3])
	if err == nil {
		entry.Timestamp = timestamp
	}

	// Парсинг запроса: "GET /path HTTP/1.1"
	request := matches[4]
	requestPattern := regexp.MustCompile(`^(\S+)\s+(\S+)\s*(\S*)`)
	reqMatches := requestPattern.FindStringSubmatch(request)
	if reqMatches != nil {
		entry.Method = reqMatches[1]
		entry.Path = reqMatches[2]
		entry.Extra["protocol"] = reqMatches[3]
	}

	entry.StatusCode, _ = strconv.Atoi(matches[5])
	entry.BytesSent, _ = strconv.ParseInt(matches[6], 10, 64)
	entry.Referer = matches[7]
	entry.UserAgent = matches[8]

	entry.Message = request

	return entry, nil
}

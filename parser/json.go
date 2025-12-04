package parser

import (
	"encoding/json"
	"strings"
	"time"
)

// JSONParser парсер для JSON форматированных логов
type JSONParser struct{}

// NewJSONParser создает новый парсер JSON
func NewJSONParser() *JSONParser {
	return &JSONParser{}
}

func (p *JSONParser) Name() string {
	return "json"
}

func (p *JSONParser) Parse(line string) (*LogEntry, error) {
	line = strings.TrimSpace(line)
	if line == "" || line[0] != '{' {
		return nil, ErrParseError
	}

	var data map[string]interface{}
	if err := json.Unmarshal([]byte(line), &data); err != nil {
		return nil, ErrParseError
	}

	entry := &LogEntry{
		Raw:    line,
		Format: p.Name(),
		Extra:  make(map[string]interface{}),
	}

	// Извлечение стандартных полей
	entry.Timestamp = extractTimestamp(data)
	entry.Level = extractString(data, "level", "severity", "log_level", "loglevel")
	entry.Message = extractString(data, "message", "msg", "text", "log")
	entry.Source = extractString(data, "source", "logger", "name", "service")
	entry.Host = extractString(data, "host", "hostname", "server")
	entry.Method = extractString(data, "method", "http_method", "request_method")
	entry.Path = extractString(data, "path", "url", "uri", "request_uri")
	entry.StatusCode = extractInt(data, "status", "status_code", "statusCode", "http_status")
	entry.BytesSent = extractInt64(data, "bytes", "bytes_sent", "bytesSent", "size")
	entry.UserAgent = extractString(data, "user_agent", "userAgent", "http_user_agent")
	entry.IP = extractString(data, "ip", "client_ip", "clientIp", "remote_addr", "remoteAddr")
	entry.Referer = extractString(data, "referer", "referrer", "http_referer")

	// Сохраняем остальные поля в Extra
	knownFields := map[string]bool{
		"timestamp": true, "time": true, "@timestamp": true, "ts": true, "date": true,
		"level": true, "severity": true, "log_level": true, "loglevel": true,
		"message": true, "msg": true, "text": true, "log": true,
		"source": true, "logger": true, "name": true, "service": true,
		"host": true, "hostname": true, "server": true,
		"method": true, "http_method": true, "request_method": true,
		"path": true, "url": true, "uri": true, "request_uri": true,
		"status": true, "status_code": true, "statusCode": true, "http_status": true,
		"bytes": true, "bytes_sent": true, "bytesSent": true, "size": true,
		"user_agent": true, "userAgent": true, "http_user_agent": true,
		"ip": true, "client_ip": true, "clientIp": true, "remote_addr": true, "remoteAddr": true,
		"referer": true, "referrer": true, "http_referer": true,
	}

	for key, value := range data {
		if !knownFields[key] {
			entry.Extra[key] = value
		}
	}

	return entry, nil
}

func extractTimestamp(data map[string]interface{}) time.Time {
	timeFields := []string{"timestamp", "time", "@timestamp", "ts", "date", "datetime"}
	
	for _, field := range timeFields {
		if val, ok := data[field]; ok {
			switch v := val.(type) {
			case string:
				// Пробуем разные форматы
				formats := []string{
					time.RFC3339,
					time.RFC3339Nano,
					"2006-01-02T15:04:05",
					"2006-01-02 15:04:05",
					"2006/01/02 15:04:05",
					"02/Jan/2006:15:04:05 -0700",
				}
				for _, format := range formats {
					if t, err := time.Parse(format, v); err == nil {
						return t
					}
				}
			case float64:
				// Unix timestamp
				if v > 1e12 {
					return time.UnixMilli(int64(v))
				}
				return time.Unix(int64(v), 0)
			}
		}
	}
	return time.Time{}
}

func extractString(data map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if val, ok := data[key]; ok {
			if str, ok := val.(string); ok {
				return str
			}
		}
	}
	return ""
}

func extractInt(data map[string]interface{}, keys ...string) int {
	for _, key := range keys {
		if val, ok := data[key]; ok {
			switch v := val.(type) {
			case float64:
				return int(v)
			case int:
				return v
			}
		}
	}
	return 0
}

func extractInt64(data map[string]interface{}, keys ...string) int64 {
	for _, key := range keys {
		if val, ok := data[key]; ok {
			switch v := val.(type) {
			case float64:
				return int64(v)
			case int64:
				return v
			case int:
				return int64(v)
			}
		}
	}
	return 0
}

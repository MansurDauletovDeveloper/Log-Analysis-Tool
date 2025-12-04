package parser

import (
	"errors"
)

// Ошибки парсинга
var (
	ErrParseError = errors.New("не удалось распарсить строку")
)

// AutoParser автоматически определяет формат лога
type AutoParser struct {
	parsers []Parser
}

// NewAutoParser создает парсер с автоопределением формата
func NewAutoParser() *AutoParser {
	return &AutoParser{
		parsers: []Parser{
			NewJSONParser(),
			NewNginxParser(),
			NewApacheParser(),
			NewSyslogParser(),
		},
	}
}

func (p *AutoParser) Name() string {
	return "auto"
}

func (p *AutoParser) Parse(line string) (*LogEntry, error) {
	for _, parser := range p.parsers {
		entry, err := parser.Parse(line)
		if err == nil && entry != nil {
			return entry, nil
		}
	}
	
	// Если ни один парсер не подошел, создаем базовую запись
	return &LogEntry{
		Raw:     line,
		Message: line,
		Format:  "unknown",
		Extra:   make(map[string]interface{}),
	}, nil
}

package search

import (
	"regexp"
	"strings"

	"loganalyzer/parser"
)

// Searcher выполняет поиск по логам
type Searcher struct {
	pattern     *regexp.Regexp
	ignoreCase  bool
	invertMatch bool
	fields      []string
}

// SearchOptions опции поиска
type SearchOptions struct {
	Pattern     string
	IgnoreCase  bool
	InvertMatch bool
	Fields      []string // Поля для поиска (message, ip, path и т.д.)
}

// NewSearcher создает новый объект поиска
func NewSearcher(opts SearchOptions) (*Searcher, error) {
	patternStr := opts.Pattern
	if opts.IgnoreCase {
		patternStr = "(?i)" + patternStr
	}

	pattern, err := regexp.Compile(patternStr)
	if err != nil {
		return nil, err
	}

	fields := opts.Fields
	if len(fields) == 0 {
		fields = []string{"message", "raw"}
	}

	return &Searcher{
		pattern:     pattern,
		ignoreCase:  opts.IgnoreCase,
		invertMatch: opts.InvertMatch,
		fields:      fields,
	}, nil
}

// Match проверяет соответствие записи лога шаблону
func (s *Searcher) Match(entry *parser.LogEntry) bool {
	matched := false

	for _, field := range s.fields {
		value := s.getFieldValue(entry, field)
		if value != "" && s.pattern.MatchString(value) {
			matched = true
			break
		}
	}

	if s.invertMatch {
		return !matched
	}
	return matched
}

// FindMatches возвращает все совпадения в строке
func (s *Searcher) FindMatches(entry *parser.LogEntry) []string {
	var matches []string

	for _, field := range s.fields {
		value := s.getFieldValue(entry, field)
		if value != "" {
			found := s.pattern.FindAllString(value, -1)
			matches = append(matches, found...)
		}
	}

	return matches
}

// HighlightMatches подсвечивает совпадения в строке
func (s *Searcher) HighlightMatches(text string, highlightStart, highlightEnd string) string {
	return s.pattern.ReplaceAllStringFunc(text, func(match string) string {
		return highlightStart + match + highlightEnd
	})
}

func (s *Searcher) getFieldValue(entry *parser.LogEntry, field string) string {
	switch strings.ToLower(field) {
	case "message", "msg":
		return entry.Message
	case "raw":
		return entry.Raw
	case "ip":
		return entry.IP
	case "path", "url":
		return entry.Path
	case "method":
		return entry.Method
	case "user_agent", "useragent":
		return entry.UserAgent
	case "host":
		return entry.Host
	case "source":
		return entry.Source
	case "level":
		return entry.Level
	case "referer":
		return entry.Referer
	default:
		// Проверяем в Extra
		if val, ok := entry.Extra[field]; ok {
			if str, ok := val.(string); ok {
				return str
			}
		}
		return ""
	}
}

// MultiSearcher поиск по нескольким шаблонам
type MultiSearcher struct {
	searchers []*Searcher
	matchAll  bool // true = AND, false = OR
}

// NewMultiSearcher создает поиск по нескольким шаблонам
func NewMultiSearcher(patterns []string, matchAll bool, opts SearchOptions) (*MultiSearcher, error) {
	var searchers []*Searcher

	for _, p := range patterns {
		opts.Pattern = p
		s, err := NewSearcher(opts)
		if err != nil {
			return nil, err
		}
		searchers = append(searchers, s)
	}

	return &MultiSearcher{
		searchers: searchers,
		matchAll:  matchAll,
	}, nil
}

// Match проверяет соответствие записи шаблонам
func (ms *MultiSearcher) Match(entry *parser.LogEntry) bool {
	if ms.matchAll {
		// AND: все шаблоны должны совпасть
		for _, s := range ms.searchers {
			if !s.Match(entry) {
				return false
			}
		}
		return true
	}

	// OR: хотя бы один шаблон должен совпасть
	for _, s := range ms.searchers {
		if s.Match(entry) {
			return true
		}
	}
	return false
}

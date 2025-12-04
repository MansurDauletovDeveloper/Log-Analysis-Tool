package filter

import (
	"time"

	"loganalyzer/parser"
)

// TimeFilter фильтр по времени
type TimeFilter struct {
	From *time.Time
	To   *time.Time
}

// NewTimeFilter создает новый фильтр по времени
func NewTimeFilter(from, to *time.Time) *TimeFilter {
	return &TimeFilter{
		From: from,
		To:   to,
	}
}

// Match проверяет соответствие записи фильтру по времени
func (f *TimeFilter) Match(entry *parser.LogEntry) bool {
	if entry.Timestamp.IsZero() {
		return true // Пропускаем записи без времени
	}

	if f.From != nil && entry.Timestamp.Before(*f.From) {
		return false
	}

	if f.To != nil && entry.Timestamp.After(*f.To) {
		return false
	}

	return true
}

// ParseTimeRange парсит строку времени в различных форматах
func ParseTimeRange(timeStr string) (*time.Time, error) {
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
		"02/Jan/2006:15:04:05",
		"Jan 02 15:04:05",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, timeStr); err == nil {
			return &t, nil
		}
	}

	// Поддержка относительного времени
	return parseRelativeTime(timeStr)
}

func parseRelativeTime(timeStr string) (*time.Time, error) {
	now := time.Now()
	var t time.Time

	switch timeStr {
	case "now":
		t = now
	case "today":
		t = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	case "yesterday":
		t = time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, now.Location())
	default:
		// Парсинг форматов типа "-1h", "-30m", "-7d"
		duration, err := parseDuration(timeStr)
		if err != nil {
			return nil, err
		}
		t = now.Add(duration)
	}

	return &t, nil
}

func parseDuration(s string) (time.Duration, error) {
	// Стандартный парсинг для форматов типа "-1h30m"
	return time.ParseDuration(s)
}

// Filter объединяет различные фильтры
type Filter struct {
	TimeFilter   *TimeFilter
	LevelFilter  *LevelFilter
	StatusFilter *StatusFilter
}

// NewFilter создает новый объединенный фильтр
func NewFilter() *Filter {
	return &Filter{}
}

// Match проверяет соответствие записи всем фильтрам
func (f *Filter) Match(entry *parser.LogEntry) bool {
	if f.TimeFilter != nil && !f.TimeFilter.Match(entry) {
		return false
	}

	if f.LevelFilter != nil && !f.LevelFilter.Match(entry) {
		return false
	}

	if f.StatusFilter != nil && !f.StatusFilter.Match(entry) {
		return false
	}

	return true
}

// LevelFilter фильтр по уровню логирования
type LevelFilter struct {
	Levels    []string
	MinLevel  string
	levelRank map[string]int
}

// NewLevelFilter создает фильтр по уровню
func NewLevelFilter(levels []string, minLevel string) *LevelFilter {
	return &LevelFilter{
		Levels:   levels,
		MinLevel: minLevel,
		levelRank: map[string]int{
			"trace": 0,
			"debug": 1,
			"info":  2,
			"warn":  3,
			"warning": 3,
			"error": 4,
			"fatal": 5,
			"critical": 5,
		},
	}
}

// Match проверяет соответствие записи фильтру по уровню
func (f *LevelFilter) Match(entry *parser.LogEntry) bool {
	if len(f.Levels) > 0 {
		for _, level := range f.Levels {
			if entry.Level == level {
				return true
			}
		}
		return false
	}

	if f.MinLevel != "" {
		minRank, ok := f.levelRank[f.MinLevel]
		if !ok {
			return true
		}
		entryRank, ok := f.levelRank[entry.Level]
		if !ok {
			return true
		}
		return entryRank >= minRank
	}

	return true
}

// StatusFilter фильтр по HTTP статус-коду
type StatusFilter struct {
	Codes      []int
	MinCode    int
	MaxCode    int
	ErrorsOnly bool
}

// NewStatusFilter создает фильтр по HTTP статусу
func NewStatusFilter(codes []int, minCode, maxCode int, errorsOnly bool) *StatusFilter {
	return &StatusFilter{
		Codes:      codes,
		MinCode:    minCode,
		MaxCode:    maxCode,
		ErrorsOnly: errorsOnly,
	}
}

// Match проверяет соответствие записи фильтру по статусу
func (f *StatusFilter) Match(entry *parser.LogEntry) bool {
	if entry.StatusCode == 0 {
		return true // Пропускаем записи без статуса
	}

	if f.ErrorsOnly && entry.StatusCode < 400 {
		return false
	}

	if len(f.Codes) > 0 {
		for _, code := range f.Codes {
			if entry.StatusCode == code {
				return true
			}
		}
		return false
	}

	if f.MinCode > 0 && entry.StatusCode < f.MinCode {
		return false
	}

	if f.MaxCode > 0 && entry.StatusCode > f.MaxCode {
		return false
	}

	return true
}

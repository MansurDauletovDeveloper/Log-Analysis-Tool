package stats

import (
	"sort"
	"time"

	"loganalyzer/parser"
)

// Stats агрегированная статистика по логам
type Stats struct {
	TotalEntries   int64                   `json:"total_entries"`
	ParsedEntries  int64                   `json:"parsed_entries"`
	FailedEntries  int64                   `json:"failed_entries"`
	FirstTimestamp time.Time               `json:"first_timestamp,omitempty"`
	LastTimestamp  time.Time               `json:"last_timestamp,omitempty"`
	
	// HTTP статистика
	StatusCodes    map[int]int64           `json:"status_codes,omitempty"`
	Methods        map[string]int64        `json:"methods,omitempty"`
	TopPaths       []PathCount             `json:"top_paths,omitempty"`
	TopIPs         []IPCount               `json:"top_ips,omitempty"`
	TopUserAgents  []UserAgentCount        `json:"top_user_agents,omitempty"`
	
	// Размеры
	TotalBytes     int64                   `json:"total_bytes"`
	AvgBytes       float64                 `json:"avg_bytes"`
	
	// Уровни логирования
	Levels         map[string]int64        `json:"levels,omitempty"`
	
	// Временная статистика
	RequestsPerHour    map[string]int64    `json:"requests_per_hour,omitempty"`
	RequestsPerMinute  map[string]int64    `json:"requests_per_minute,omitempty"`
	
	// Ошибки
	ErrorRate      float64                 `json:"error_rate"`
	Errors4xx      int64                   `json:"errors_4xx"`
	Errors5xx      int64                   `json:"errors_5xx"`
}

// PathCount счетчик путей
type PathCount struct {
	Path  string `json:"path"`
	Count int64  `json:"count"`
}

// IPCount счетчик IP адресов
type IPCount struct {
	IP    string `json:"ip"`
	Count int64  `json:"count"`
}

// UserAgentCount счетчик User-Agent
type UserAgentCount struct {
	UserAgent string `json:"user_agent"`
	Count     int64  `json:"count"`
}

// Aggregator собирает статистику по логам
type Aggregator struct {
	stats         *Stats
	pathCounts    map[string]int64
	ipCounts      map[string]int64
	uaCounts      map[string]int64
	topN          int
}

// NewAggregator создает новый агрегатор
func NewAggregator(topN int) *Aggregator {
	if topN <= 0 {
		topN = 10
	}
	return &Aggregator{
		stats: &Stats{
			StatusCodes:       make(map[int]int64),
			Methods:           make(map[string]int64),
			Levels:            make(map[string]int64),
			RequestsPerHour:   make(map[string]int64),
			RequestsPerMinute: make(map[string]int64),
		},
		pathCounts: make(map[string]int64),
		ipCounts:   make(map[string]int64),
		uaCounts:   make(map[string]int64),
		topN:       topN,
	}
}

// Add добавляет запись в агрегатор
func (a *Aggregator) Add(entry *parser.LogEntry) {
	a.stats.TotalEntries++
	
	if entry.Format != "unknown" {
		a.stats.ParsedEntries++
	} else {
		a.stats.FailedEntries++
	}

	// Временные метки
	if !entry.Timestamp.IsZero() {
		if a.stats.FirstTimestamp.IsZero() || entry.Timestamp.Before(a.stats.FirstTimestamp) {
			a.stats.FirstTimestamp = entry.Timestamp
		}
		if a.stats.LastTimestamp.IsZero() || entry.Timestamp.After(a.stats.LastTimestamp) {
			a.stats.LastTimestamp = entry.Timestamp
		}

		// Статистика по времени
		hourKey := entry.Timestamp.Format("2006-01-02 15:00")
		minuteKey := entry.Timestamp.Format("2006-01-02 15:04")
		a.stats.RequestsPerHour[hourKey]++
		a.stats.RequestsPerMinute[minuteKey]++
	}

	// HTTP статистика
	if entry.StatusCode > 0 {
		a.stats.StatusCodes[entry.StatusCode]++
		
		if entry.StatusCode >= 400 && entry.StatusCode < 500 {
			a.stats.Errors4xx++
		} else if entry.StatusCode >= 500 {
			a.stats.Errors5xx++
		}
	}

	if entry.Method != "" {
		a.stats.Methods[entry.Method]++
	}

	if entry.Path != "" {
		a.pathCounts[entry.Path]++
	}

	if entry.IP != "" {
		a.ipCounts[entry.IP]++
	}

	if entry.UserAgent != "" {
		a.uaCounts[entry.UserAgent]++
	}

	// Размеры
	a.stats.TotalBytes += entry.BytesSent

	// Уровни
	if entry.Level != "" {
		a.stats.Levels[entry.Level]++
	}
}

// GetStats возвращает финальную статистику
func (a *Aggregator) GetStats() *Stats {
	// Рассчитываем средние значения
	if a.stats.TotalEntries > 0 {
		a.stats.AvgBytes = float64(a.stats.TotalBytes) / float64(a.stats.TotalEntries)
		totalErrors := a.stats.Errors4xx + a.stats.Errors5xx
		a.stats.ErrorRate = float64(totalErrors) / float64(a.stats.TotalEntries) * 100
	}

	// Top N
	a.stats.TopPaths = a.getTopPaths()
	a.stats.TopIPs = a.getTopIPs()
	a.stats.TopUserAgents = a.getTopUserAgents()

	return a.stats
}

func (a *Aggregator) getTopPaths() []PathCount {
	return getTopN(a.pathCounts, a.topN, func(k string, v int64) PathCount {
		return PathCount{Path: k, Count: v}
	})
}

func (a *Aggregator) getTopIPs() []IPCount {
	return getTopN(a.ipCounts, a.topN, func(k string, v int64) IPCount {
		return IPCount{IP: k, Count: v}
	})
}

func (a *Aggregator) getTopUserAgents() []UserAgentCount {
	return getTopN(a.uaCounts, a.topN, func(k string, v int64) UserAgentCount {
		return UserAgentCount{UserAgent: k, Count: v}
	})
}

type kv struct {
	key   string
	value int64
}

func getTopN[T any](m map[string]int64, n int, convert func(string, int64) T) []T {
	kvs := make([]kv, 0, len(m))
	for k, v := range m {
		kvs = append(kvs, kv{k, v})
	}

	sort.Slice(kvs, func(i, j int) bool {
		return kvs[i].value > kvs[j].value
	})

	if len(kvs) > n {
		kvs = kvs[:n]
	}

	result := make([]T, len(kvs))
	for i, item := range kvs {
		result[i] = convert(item.key, item.value)
	}

	return result
}

// TimeSeriesStats статистика по временным интервалам
type TimeSeriesStats struct {
	Interval    time.Duration           `json:"interval"`
	Buckets     []TimeBucket            `json:"buckets"`
}

// TimeBucket один временной интервал
type TimeBucket struct {
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	Count      int64     `json:"count"`
	Errors     int64     `json:"errors"`
	AvgLatency float64   `json:"avg_latency,omitempty"`
}

// GetTimeSeries генерирует временную статистику
func (a *Aggregator) GetTimeSeries(interval time.Duration) *TimeSeriesStats {
	if a.stats.FirstTimestamp.IsZero() || a.stats.LastTimestamp.IsZero() {
		return nil
	}

	ts := &TimeSeriesStats{
		Interval: interval,
	}

	// Группируем по интервалам
	bucketData := make(map[time.Time]*TimeBucket)
	
	current := a.stats.FirstTimestamp.Truncate(interval)
	end := a.stats.LastTimestamp.Add(interval)

	for !current.After(end) {
		bucketData[current] = &TimeBucket{
			Start: current,
			End:   current.Add(interval),
		}
		current = current.Add(interval)
	}

	ts.Buckets = make([]TimeBucket, 0, len(bucketData))
	for _, bucket := range bucketData {
		ts.Buckets = append(ts.Buckets, *bucket)
	}

	sort.Slice(ts.Buckets, func(i, j int) bool {
		return ts.Buckets[i].Start.Before(ts.Buckets[j].Start)
	})

	return ts
}

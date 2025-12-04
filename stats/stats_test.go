package stats

import (
	"testing"
	"time"

	"loganalyzer/parser"
)

func TestAggregator(t *testing.T) {
	agg := NewAggregator(5)

	entries := []*parser.LogEntry{
		{
			Timestamp:  time.Date(2025, 12, 4, 10, 0, 0, 0, time.UTC),
			StatusCode: 200,
			Method:     "GET",
			Path:       "/api/users",
			IP:         "192.168.1.1",
			BytesSent:  1000,
			Format:     "nginx",
		},
		{
			Timestamp:  time.Date(2025, 12, 4, 10, 1, 0, 0, time.UTC),
			StatusCode: 200,
			Method:     "GET",
			Path:       "/api/users",
			IP:         "192.168.1.1",
			BytesSent:  1000,
			Format:     "nginx",
		},
		{
			Timestamp:  time.Date(2025, 12, 4, 10, 2, 0, 0, time.UTC),
			StatusCode: 404,
			Method:     "GET",
			Path:       "/api/notfound",
			IP:         "192.168.1.2",
			BytesSent:  100,
			Format:     "nginx",
		},
		{
			Timestamp:  time.Date(2025, 12, 4, 10, 3, 0, 0, time.UTC),
			StatusCode: 500,
			Method:     "POST",
			Path:       "/api/orders",
			IP:         "192.168.1.3",
			BytesSent:  50,
			Format:     "nginx",
		},
	}

	for _, entry := range entries {
		agg.Add(entry)
	}

	stats := agg.GetStats()

	// Проверка общей статистики
	if stats.TotalEntries != 4 {
		t.Errorf("TotalEntries = %d, want 4", stats.TotalEntries)
	}

	if stats.ParsedEntries != 4 {
		t.Errorf("ParsedEntries = %d, want 4", stats.ParsedEntries)
	}

	// Проверка статус-кодов
	if stats.StatusCodes[200] != 2 {
		t.Errorf("StatusCodes[200] = %d, want 2", stats.StatusCodes[200])
	}

	if stats.StatusCodes[404] != 1 {
		t.Errorf("StatusCodes[404] = %d, want 1", stats.StatusCodes[404])
	}

	// Проверка ошибок
	if stats.Errors4xx != 1 {
		t.Errorf("Errors4xx = %d, want 1", stats.Errors4xx)
	}

	if stats.Errors5xx != 1 {
		t.Errorf("Errors5xx = %d, want 1", stats.Errors5xx)
	}

	// Проверка методов
	if stats.Methods["GET"] != 3 {
		t.Errorf("Methods[GET] = %d, want 3", stats.Methods["GET"])
	}

	if stats.Methods["POST"] != 1 {
		t.Errorf("Methods[POST] = %d, want 1", stats.Methods["POST"])
	}

	// Проверка байтов
	expectedTotal := int64(2150)
	if stats.TotalBytes != expectedTotal {
		t.Errorf("TotalBytes = %d, want %d", stats.TotalBytes, expectedTotal)
	}

	expectedAvg := float64(2150) / 4
	if stats.AvgBytes != expectedAvg {
		t.Errorf("AvgBytes = %f, want %f", stats.AvgBytes, expectedAvg)
	}

	// Проверка топ путей
	if len(stats.TopPaths) == 0 {
		t.Error("TopPaths is empty")
	} else if stats.TopPaths[0].Path != "/api/users" {
		t.Errorf("TopPaths[0].Path = %s, want /api/users", stats.TopPaths[0].Path)
	}

	// Проверка временного диапазона
	expectedFirst := time.Date(2025, 12, 4, 10, 0, 0, 0, time.UTC)
	if !stats.FirstTimestamp.Equal(expectedFirst) {
		t.Errorf("FirstTimestamp = %v, want %v", stats.FirstTimestamp, expectedFirst)
	}

	expectedLast := time.Date(2025, 12, 4, 10, 3, 0, 0, time.UTC)
	if !stats.LastTimestamp.Equal(expectedLast) {
		t.Errorf("LastTimestamp = %v, want %v", stats.LastTimestamp, expectedLast)
	}
}

func TestErrorRate(t *testing.T) {
	agg := NewAggregator(10)

	// 8 успешных, 2 ошибки = 20% error rate
	for i := 0; i < 8; i++ {
		agg.Add(&parser.LogEntry{StatusCode: 200, Format: "nginx"})
	}
	agg.Add(&parser.LogEntry{StatusCode: 404, Format: "nginx"})
	agg.Add(&parser.LogEntry{StatusCode: 500, Format: "nginx"})

	stats := agg.GetStats()

	if stats.ErrorRate != 20.0 {
		t.Errorf("ErrorRate = %f, want 20.0", stats.ErrorRate)
	}
}

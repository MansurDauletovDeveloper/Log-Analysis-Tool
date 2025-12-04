package export

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"

	"loganalyzer/parser"
	"loganalyzer/stats"
)

// Format тип формата экспорта
type Format string

const (
	FormatJSON Format = "json"
	FormatCSV  Format = "csv"
)

// Exporter экспортирует данные в различные форматы
type Exporter struct {
	format Format
	writer io.Writer
}

// NewExporter создает новый экспортер
func NewExporter(format Format, writer io.Writer) *Exporter {
	return &Exporter{
		format: format,
		writer: writer,
	}
}

// NewFileExporter создает экспортер в файл
func NewFileExporter(format Format, filename string) (*Exporter, error) {
	file, err := os.Create(filename)
	if err != nil {
		return nil, err
	}
	return &Exporter{
		format: format,
		writer: file,
	}, nil
}

// ExportEntries экспортирует записи логов
func (e *Exporter) ExportEntries(entries []*parser.LogEntry) error {
	switch e.format {
	case FormatJSON:
		return e.exportEntriesJSON(entries)
	case FormatCSV:
		return e.exportEntriesCSV(entries)
	default:
		return fmt.Errorf("неподдерживаемый формат: %s", e.format)
	}
}

func (e *Exporter) exportEntriesJSON(entries []*parser.LogEntry) error {
	encoder := json.NewEncoder(e.writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(entries)
}

func (e *Exporter) exportEntriesCSV(entries []*parser.LogEntry) error {
	writer := csv.NewWriter(e.writer)
	defer writer.Flush()

	// Заголовки
	headers := []string{
		"timestamp", "level", "message", "source", "host",
		"method", "path", "status_code", "bytes_sent",
		"ip", "user_agent", "referer", "format", "line_number",
	}
	if err := writer.Write(headers); err != nil {
		return err
	}

	// Данные
	for _, entry := range entries {
		row := []string{
			entry.Timestamp.Format("2006-01-02T15:04:05Z07:00"),
			entry.Level,
			entry.Message,
			entry.Source,
			entry.Host,
			entry.Method,
			entry.Path,
			strconv.Itoa(entry.StatusCode),
			strconv.FormatInt(entry.BytesSent, 10),
			entry.IP,
			entry.UserAgent,
			entry.Referer,
			entry.Format,
			strconv.Itoa(entry.LineNumber),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

// ExportStats экспортирует статистику
func (e *Exporter) ExportStats(s *stats.Stats) error {
	switch e.format {
	case FormatJSON:
		return e.exportStatsJSON(s)
	case FormatCSV:
		return e.exportStatsCSV(s)
	default:
		return fmt.Errorf("неподдерживаемый формат: %s", e.format)
	}
}

func (e *Exporter) exportStatsJSON(s *stats.Stats) error {
	encoder := json.NewEncoder(e.writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(s)
}

func (e *Exporter) exportStatsCSV(s *stats.Stats) error {
	writer := csv.NewWriter(e.writer)
	defer writer.Flush()

	// Общая статистика
	writer.Write([]string{"Metric", "Value"})
	writer.Write([]string{"Total Entries", strconv.FormatInt(s.TotalEntries, 10)})
	writer.Write([]string{"Parsed Entries", strconv.FormatInt(s.ParsedEntries, 10)})
	writer.Write([]string{"Failed Entries", strconv.FormatInt(s.FailedEntries, 10)})
	writer.Write([]string{"Total Bytes", strconv.FormatInt(s.TotalBytes, 10)})
	writer.Write([]string{"Average Bytes", fmt.Sprintf("%.2f", s.AvgBytes)})
	writer.Write([]string{"Error Rate", fmt.Sprintf("%.2f%%", s.ErrorRate)})
	writer.Write([]string{"4xx Errors", strconv.FormatInt(s.Errors4xx, 10)})
	writer.Write([]string{"5xx Errors", strconv.FormatInt(s.Errors5xx, 10)})
	
	if !s.FirstTimestamp.IsZero() {
		writer.Write([]string{"First Timestamp", s.FirstTimestamp.Format("2006-01-02T15:04:05Z07:00")})
	}
	if !s.LastTimestamp.IsZero() {
		writer.Write([]string{"Last Timestamp", s.LastTimestamp.Format("2006-01-02T15:04:05Z07:00")})
	}

	writer.Write([]string{""})
	writer.Write([]string{"Status Codes"})
	for code, count := range s.StatusCodes {
		writer.Write([]string{strconv.Itoa(code), strconv.FormatInt(count, 10)})
	}

	writer.Write([]string{""})
	writer.Write([]string{"Methods"})
	for method, count := range s.Methods {
		writer.Write([]string{method, strconv.FormatInt(count, 10)})
	}

	writer.Write([]string{""})
	writer.Write([]string{"Top Paths"})
	for _, p := range s.TopPaths {
		writer.Write([]string{p.Path, strconv.FormatInt(p.Count, 10)})
	}

	writer.Write([]string{""})
	writer.Write([]string{"Top IPs"})
	for _, ip := range s.TopIPs {
		writer.Write([]string{ip.IP, strconv.FormatInt(ip.Count, 10)})
	}

	return nil
}

// Close закрывает writer если это файл
func (e *Exporter) Close() error {
	if closer, ok := e.writer.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}

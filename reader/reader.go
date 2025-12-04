package reader

import (
	"bufio"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"

	"loganalyzer/parser"
)

// Reader читает лог-файлы
type Reader struct {
	parser     parser.Parser
	lineNumber int
}

// NewReader создает новый ридер
func NewReader(p parser.Parser) *Reader {
	return &Reader{
		parser: p,
	}
}

// ReadFile читает и парсит лог-файл
func (r *Reader) ReadFile(filename string) ([]*parser.LogEntry, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var reader io.Reader = file

	// Поддержка gzip файлов
	if strings.HasSuffix(strings.ToLower(filename), ".gz") {
		gzReader, err := gzip.NewReader(file)
		if err != nil {
			return nil, err
		}
		defer gzReader.Close()
		reader = gzReader
	}

	return r.readFromReader(reader)
}

// ReadFromReader читает логи из io.Reader
func (r *Reader) ReadFromReader(reader io.Reader) ([]*parser.LogEntry, error) {
	return r.readFromReader(reader)
}

func (r *Reader) readFromReader(reader io.Reader) ([]*parser.LogEntry, error) {
	var entries []*parser.LogEntry
	scanner := bufio.NewScanner(reader)
	
	// Увеличиваем буфер для длинных строк
	const maxCapacity = 1024 * 1024 // 1MB
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)

	r.lineNumber = 0

	for scanner.Scan() {
		r.lineNumber++
		line := scanner.Text()
		
		if strings.TrimSpace(line) == "" {
			continue
		}

		entry, err := r.parser.Parse(line)
		if err != nil {
			// Создаем запись с raw данными для непарсируемых строк
			entry = &parser.LogEntry{
				Raw:        line,
				Message:    line,
				Format:     "unknown",
				LineNumber: r.lineNumber,
				Extra:      make(map[string]interface{}),
			}
		} else {
			entry.LineNumber = r.lineNumber
		}

		entries = append(entries, entry)
	}

	return entries, scanner.Err()
}

// StreamFile читает файл построчно с callback
func (r *Reader) StreamFile(filename string, callback func(*parser.LogEntry) error) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var reader io.Reader = file

	if strings.HasSuffix(strings.ToLower(filename), ".gz") {
		gzReader, err := gzip.NewReader(file)
		if err != nil {
			return err
		}
		defer gzReader.Close()
		reader = gzReader
	}

	return r.streamFromReader(reader, callback)
}

func (r *Reader) streamFromReader(reader io.Reader, callback func(*parser.LogEntry) error) error {
	scanner := bufio.NewScanner(reader)
	
	const maxCapacity = 1024 * 1024
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)

	r.lineNumber = 0

	for scanner.Scan() {
		r.lineNumber++
		line := scanner.Text()
		
		if strings.TrimSpace(line) == "" {
			continue
		}

		entry, err := r.parser.Parse(line)
		if err != nil {
			entry = &parser.LogEntry{
				Raw:        line,
				Message:    line,
				Format:     "unknown",
				LineNumber: r.lineNumber,
				Extra:      make(map[string]interface{}),
			}
		} else {
			entry.LineNumber = r.lineNumber
		}

		if err := callback(entry); err != nil {
			return err
		}
	}

	return scanner.Err()
}

// ReadDirectory читает все лог-файлы из директории
func (r *Reader) ReadDirectory(dir string, pattern string) ([]*parser.LogEntry, error) {
	var entries []*parser.LogEntry

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Проверяем паттерн
		if pattern != "" {
			matched, err := filepath.Match(pattern, info.Name())
			if err != nil {
				return err
			}
			if !matched {
				return nil
			}
		}

		// Читаем файл
		fileEntries, err := r.ReadFile(path)
		if err != nil {
			return err
		}

		// Добавляем источник
		for _, entry := range fileEntries {
			entry.Source = path
		}

		entries = append(entries, fileEntries...)
		return nil
	})

	return entries, err
}

// Tail читает последние N строк файла
func (r *Reader) Tail(filename string, lines int) ([]*parser.LogEntry, error) {
	allEntries, err := r.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	if len(allEntries) <= lines {
		return allEntries, nil
	}

	return allEntries[len(allEntries)-lines:], nil
}

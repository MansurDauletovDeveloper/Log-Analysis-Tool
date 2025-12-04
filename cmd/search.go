package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"loganalyzer/export"
	"loganalyzer/filter"
	"loganalyzer/parser"
	"loganalyzer/reader"
	"loganalyzer/search"
)

var searchCmd = &cobra.Command{
	Use:   "search [pattern] [files...]",
	Short: "Поиск по регулярному выражению",
	Long: `Поиск по лог-файлам с использованием регулярных выражений.

Примеры:
  loganalyzer search "error" access.log
  loganalyzer search -i "warning|error" /var/log/*.log
  loganalyzer search --field ip "192.168.1.*" nginx.log`,
	Args: cobra.MinimumNArgs(1),
	RunE: runSearch,
}

var (
	searchIgnoreCase  bool
	searchInvert      bool
	searchFields      []string
	searchFrom        string
	searchTo          string
	searchLevel       string
	searchStatus      int
	searchCount       bool
	searchContext     int
	searchExportJSON  bool
	searchExportCSV   string
)

func init() {
	rootCmd.AddCommand(searchCmd)

	searchCmd.Flags().BoolVarP(&searchIgnoreCase, "ignore-case", "i", false, "Игнорировать регистр")
	searchCmd.Flags().BoolVarP(&searchInvert, "invert", "v", false, "Инвертировать совпадение")
	searchCmd.Flags().StringSliceVar(&searchFields, "field", []string{}, "Поля для поиска (message, ip, path, ...)")
	searchCmd.Flags().StringVar(&searchFrom, "from", "", "Начальное время (RFC3339 или относительное)")
	searchCmd.Flags().StringVar(&searchTo, "to", "", "Конечное время")
	searchCmd.Flags().StringVar(&searchLevel, "level", "", "Фильтр по уровню логирования")
	searchCmd.Flags().IntVar(&searchStatus, "status", 0, "Фильтр по HTTP статусу")
	searchCmd.Flags().BoolVarP(&searchCount, "count", "c", false, "Только количество совпадений")
	searchCmd.Flags().IntVarP(&searchContext, "context", "C", 0, "Показать N строк контекста")
	searchCmd.Flags().BoolVar(&searchExportJSON, "json", false, "Вывод в формате JSON")
	searchCmd.Flags().StringVar(&searchExportCSV, "csv", "", "Экспорт в CSV файл")
}

func runSearch(cmd *cobra.Command, args []string) error {
	pattern := args[0]
	files := args[1:]

	// Создаем searcher
	searchOpts := search.SearchOptions{
		Pattern:     pattern,
		IgnoreCase:  searchIgnoreCase,
		InvertMatch: searchInvert,
		Fields:      searchFields,
	}

	searcher, err := search.NewSearcher(searchOpts)
	if err != nil {
		return fmt.Errorf("ошибка создания поисковика: %w", err)
	}

	// Создаем фильтры
	f := filter.NewFilter()

	if searchFrom != "" || searchTo != "" {
		var from, to *time.Time
		if searchFrom != "" {
			t, err := filter.ParseTimeRange(searchFrom)
			if err != nil {
				return fmt.Errorf("ошибка парсинга времени from: %w", err)
			}
			from = t
		}
		if searchTo != "" {
			t, err := filter.ParseTimeRange(searchTo)
			if err != nil {
				return fmt.Errorf("ошибка парсинга времени to: %w", err)
			}
			to = t
		}
		f.TimeFilter = filter.NewTimeFilter(from, to)
	}

	if searchLevel != "" {
		f.LevelFilter = filter.NewLevelFilter([]string{searchLevel}, "")
	}

	if searchStatus != 0 {
		f.StatusFilter = filter.NewStatusFilter([]int{searchStatus}, 0, 0, false)
	}

	// Получаем формат
	format, _ := cmd.Flags().GetString("format")
	p := parser.GetParser(parser.FormatType(format))
	r := reader.NewReader(p)

	var matchedEntries []*parser.LogEntry
	matchCount := 0

	// Обработка файлов или stdin
	if len(files) == 0 {
		// Читаем из stdin
		scanner := bufio.NewScanner(os.Stdin)
		lineNum := 0
		for scanner.Scan() {
			lineNum++
			line := scanner.Text()
			entry, _ := p.Parse(line)
			if entry == nil {
				entry = &parser.LogEntry{
					Raw:        line,
					Message:    line,
					LineNumber: lineNum,
				}
			}
			entry.LineNumber = lineNum

			if !f.Match(entry) {
				continue
			}

			if searcher.Match(entry) {
				matchCount++
				if !searchCount {
					matchedEntries = append(matchedEntries, entry)
				}
			}
		}
	} else {
		for _, file := range files {
			entries, err := r.ReadFile(file)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Ошибка чтения %s: %v\n", file, err)
				continue
			}

			for _, entry := range entries {
				if !f.Match(entry) {
					continue
				}

				if searcher.Match(entry) {
					matchCount++
					entry.Source = file
					if !searchCount {
						matchedEntries = append(matchedEntries, entry)
					}
				}
			}
		}
	}

	// Вывод результатов
	if searchCount {
		fmt.Printf("%d\n", matchCount)
		return nil
	}

	// Экспорт в CSV
	if searchExportCSV != "" {
		exp, err := export.NewFileExporter(export.FormatCSV, searchExportCSV)
		if err != nil {
			return err
		}
		defer exp.Close()
		return exp.ExportEntries(matchedEntries)
	}

	// JSON вывод
	if searchExportJSON {
		exp := export.NewExporter(export.FormatJSON, os.Stdout)
		return exp.ExportEntries(matchedEntries)
	}

	// Обычный вывод
	for _, entry := range matchedEntries {
		printEntry(entry, searcher, searchContext > 0)
	}

	fmt.Fprintf(os.Stderr, "\nНайдено: %d совпадений\n", matchCount)
	return nil
}

func printEntry(entry *parser.LogEntry, searcher *search.Searcher, showContext bool) {
	var sb strings.Builder

	if entry.Source != "" {
		sb.WriteString(fmt.Sprintf("\033[35m%s\033[0m:", entry.Source))
	}

	sb.WriteString(fmt.Sprintf("\033[32m%d\033[0m: ", entry.LineNumber))

	// Подсветка совпадений
	highlighted := searcher.HighlightMatches(entry.Raw, "\033[1;31m", "\033[0m")
	sb.WriteString(highlighted)

	fmt.Println(sb.String())
}

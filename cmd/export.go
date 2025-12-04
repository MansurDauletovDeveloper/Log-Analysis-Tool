package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"loganalyzer/export"
	"loganalyzer/filter"
	"loganalyzer/parser"
	"loganalyzer/reader"
)

var exportCmd = &cobra.Command{
	Use:   "export [files...]",
	Short: "Экспорт логов в JSON/CSV",
	Long: `Экспорт лог-файлов в форматы JSON или CSV.

Примеры:
  loganalyzer export --json access.log > logs.json
  loganalyzer export --csv logs.csv access.log
  loganalyzer export --from -1h --csv recent.csv access.log`,
	Args: cobra.MinimumNArgs(1),
	RunE: runExport,
}

var (
	exportJSON     bool
	exportCSVFile  string
	exportFrom     string
	exportTo       string
	exportLevel    string
	exportErrors   bool
)

func init() {
	rootCmd.AddCommand(exportCmd)

	exportCmd.Flags().BoolVar(&exportJSON, "json", false, "Экспорт в JSON (stdout)")
	exportCmd.Flags().StringVar(&exportCSVFile, "csv", "", "Экспорт в CSV файл")
	exportCmd.Flags().StringVar(&exportFrom, "from", "", "Начальное время")
	exportCmd.Flags().StringVar(&exportTo, "to", "", "Конечное время")
	exportCmd.Flags().StringVar(&exportLevel, "level", "", "Фильтр по уровню")
	exportCmd.Flags().BoolVar(&exportErrors, "errors", false, "Только ошибки (4xx, 5xx)")
}

func runExport(cmd *cobra.Command, args []string) error {
	if !exportJSON && exportCSVFile == "" {
		return fmt.Errorf("укажите формат экспорта: --json или --csv <файл>")
	}

	format, _ := cmd.Flags().GetString("format")
	p := parser.GetParser(parser.FormatType(format))
	r := reader.NewReader(p)

	// Создаем фильтры
	f := filter.NewFilter()

	if exportFrom != "" || exportTo != "" {
		var from, to *time.Time
		if exportFrom != "" {
			t, err := filter.ParseTimeRange(exportFrom)
			if err != nil {
				return fmt.Errorf("ошибка парсинга времени from: %w", err)
			}
			from = t
		}
		if exportTo != "" {
			t, err := filter.ParseTimeRange(exportTo)
			if err != nil {
				return fmt.Errorf("ошибка парсинга времени to: %w", err)
			}
			to = t
		}
		f.TimeFilter = filter.NewTimeFilter(from, to)
	}

	if exportLevel != "" {
		f.LevelFilter = filter.NewLevelFilter([]string{exportLevel}, "")
	}

	if exportErrors {
		f.StatusFilter = filter.NewStatusFilter(nil, 400, 599, false)
	}

	var allEntries []*parser.LogEntry

	for _, file := range args {
		entries, err := r.ReadFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка чтения %s: %v\n", file, err)
			continue
		}

		for _, entry := range entries {
			if f.Match(entry) {
				entry.Source = file
				allEntries = append(allEntries, entry)
			}
		}
	}

	// Экспорт
	if exportCSVFile != "" {
		exp, err := export.NewFileExporter(export.FormatCSV, exportCSVFile)
		if err != nil {
			return err
		}
		defer exp.Close()
		
		if err := exp.ExportEntries(allEntries); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "Экспортировано %d записей в %s\n", len(allEntries), exportCSVFile)
		return nil
	}

	// JSON в stdout
	exp := export.NewExporter(export.FormatJSON, os.Stdout)
	return exp.ExportEntries(allEntries)
}

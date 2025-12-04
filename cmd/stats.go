package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"loganalyzer/export"
	"loganalyzer/parser"
	"loganalyzer/reader"
	"loganalyzer/stats"
)

var statsCmd = &cobra.Command{
	Use:   "stats [files...]",
	Short: "Показать статистику по логам",
	Long: `Агрегация и статистика по лог-файлам.

Примеры:
  loganalyzer stats access.log
  loganalyzer stats --top 20 /var/log/nginx/*.log
  loganalyzer stats --json access.log > stats.json`,
	Args: cobra.MinimumNArgs(1),
	RunE: runStats,
}

var (
	statsTopN       int
	statsExportJSON bool
	statsExportCSV  string
)

func init() {
	rootCmd.AddCommand(statsCmd)

	statsCmd.Flags().IntVar(&statsTopN, "top", 10, "Количество топ записей")
	statsCmd.Flags().BoolVar(&statsExportJSON, "json", false, "Вывод в формате JSON")
	statsCmd.Flags().StringVar(&statsExportCSV, "csv", "", "Экспорт в CSV файл")
}

func runStats(cmd *cobra.Command, args []string) error {
	format, _ := cmd.Flags().GetString("format")
	p := parser.GetParser(parser.FormatType(format))
	r := reader.NewReader(p)
	aggregator := stats.NewAggregator(statsTopN)

	for _, file := range args {
		entries, err := r.ReadFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка чтения %s: %v\n", file, err)
			continue
		}

		for _, entry := range entries {
			aggregator.Add(entry)
		}
	}

	s := aggregator.GetStats()

	// Экспорт в CSV
	if statsExportCSV != "" {
		exp, err := export.NewFileExporter(export.FormatCSV, statsExportCSV)
		if err != nil {
			return err
		}
		defer exp.Close()
		return exp.ExportStats(s)
	}

	// JSON вывод
	if statsExportJSON {
		exp := export.NewExporter(export.FormatJSON, os.Stdout)
		return exp.ExportStats(s)
	}

	// Красивый вывод в консоль
	printStats(s)
	return nil
}

func printStats(s *stats.Stats) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	fmt.Fprintln(w, "═══════════════════════════════════════════════════════════════")
	fmt.Fprintln(w, "                      СТАТИСТИКА ЛОГОВ")
	fmt.Fprintln(w, "═══════════════════════════════════════════════════════════════")
	fmt.Fprintln(w)

	fmt.Fprintln(w, "ОБЩАЯ ИНФОРМАЦИЯ")
	fmt.Fprintln(w, "─────────────────────────────────────────────────────────────")
	fmt.Fprintf(w, "Всего записей:\t%d\n", s.TotalEntries)
	fmt.Fprintf(w, "Успешно распарсено:\t%d\n", s.ParsedEntries)
	fmt.Fprintf(w, "Ошибки парсинга:\t%d\n", s.FailedEntries)
	fmt.Fprintf(w, "Всего байт:\t%d\n", s.TotalBytes)
	fmt.Fprintf(w, "Средний размер:\t%.2f байт\n", s.AvgBytes)
	fmt.Fprintf(w, "Процент ошибок:\t%.2f%%\n", s.ErrorRate)
	fmt.Fprintf(w, "Ошибки 4xx:\t%d\n", s.Errors4xx)
	fmt.Fprintf(w, "Ошибки 5xx:\t%d\n", s.Errors5xx)

	if !s.FirstTimestamp.IsZero() {
		fmt.Fprintf(w, "Начало периода:\t%s\n", s.FirstTimestamp.Format("2006-01-02 15:04:05"))
		fmt.Fprintf(w, "Конец периода:\t%s\n", s.LastTimestamp.Format("2006-01-02 15:04:05"))
		fmt.Fprintf(w, "Длительность:\t%s\n", s.LastTimestamp.Sub(s.FirstTimestamp))
	}

	w.Flush()
	fmt.Println()

	// HTTP методы
	if len(s.Methods) > 0 {
		fmt.Println("HTTP МЕТОДЫ")
		fmt.Println("─────────────────────────────────────────────────────────────")
		for method, count := range s.Methods {
			fmt.Printf("  %-10s %d\n", method, count)
		}
		fmt.Println()
	}

	// Статус коды
	if len(s.StatusCodes) > 0 {
		fmt.Println("HTTP СТАТУС КОДЫ")
		fmt.Println("─────────────────────────────────────────────────────────────")
		for code, count := range s.StatusCodes {
			status := getStatusText(code)
			fmt.Printf("  %d %-20s %d\n", code, status, count)
		}
		fmt.Println()
	}

	// Уровни логирования
	if len(s.Levels) > 0 {
		fmt.Println("УРОВНИ ЛОГИРОВАНИЯ")
		fmt.Println("─────────────────────────────────────────────────────────────")
		for level, count := range s.Levels {
			fmt.Printf("  %-10s %d\n", level, count)
		}
		fmt.Println()
	}

	// Топ путей
	if len(s.TopPaths) > 0 {
		fmt.Println("ТОП ПУТЕЙ")
		fmt.Println("─────────────────────────────────────────────────────────────")
		for i, p := range s.TopPaths {
			fmt.Printf("  %2d. %-50s %d\n", i+1, truncate(p.Path, 50), p.Count)
		}
		fmt.Println()
	}

	// Топ IP
	if len(s.TopIPs) > 0 {
		fmt.Println("ТОП IP АДРЕСОВ")
		fmt.Println("─────────────────────────────────────────────────────────────")
		for i, ip := range s.TopIPs {
			fmt.Printf("  %2d. %-20s %d\n", i+1, ip.IP, ip.Count)
		}
		fmt.Println()
	}

	// Топ User-Agents
	if len(s.TopUserAgents) > 0 {
		fmt.Println("ТОП USER-AGENTS")
		fmt.Println("─────────────────────────────────────────────────────────────")
		for i, ua := range s.TopUserAgents {
			fmt.Printf("  %2d. %-60s %d\n", i+1, truncate(ua.UserAgent, 60), ua.Count)
		}
	}
}

func getStatusText(code int) string {
	switch code {
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 204:
		return "No Content"
	case 301:
		return "Moved Permanently"
	case 302:
		return "Found"
	case 304:
		return "Not Modified"
	case 400:
		return "Bad Request"
	case 401:
		return "Unauthorized"
	case 403:
		return "Forbidden"
	case 404:
		return "Not Found"
	case 500:
		return "Internal Server Error"
	case 502:
		return "Bad Gateway"
	case 503:
		return "Service Unavailable"
	default:
		return ""
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

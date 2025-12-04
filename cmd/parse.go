package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"loganalyzer/parser"
	"loganalyzer/reader"
)

var parseCmd = &cobra.Command{
	Use:   "parse [files...]",
	Short: "Парсинг и отображение логов",
	Long: `Парсинг лог-файлов и вывод в структурированном виде.

Примеры:
  loganalyzer parse access.log
  loganalyzer parse -f nginx /var/log/nginx/*.log
  loganalyzer parse --tail 100 access.log`,
	Args: cobra.MinimumNArgs(1),
	RunE: runParse,
}

var (
	parseTail     int
	parseHead     int
	parseRaw      bool
	parseShowLine bool
)

func init() {
	rootCmd.AddCommand(parseCmd)

	parseCmd.Flags().IntVar(&parseTail, "tail", 0, "Показать последние N строк")
	parseCmd.Flags().IntVar(&parseHead, "head", 0, "Показать первые N строк")
	parseCmd.Flags().BoolVar(&parseRaw, "raw", false, "Показать необработанные строки")
	parseCmd.Flags().BoolVarP(&parseShowLine, "line-numbers", "n", false, "Показать номера строк")
}

func runParse(cmd *cobra.Command, args []string) error {
	format, _ := cmd.Flags().GetString("format")
	p := parser.GetParser(parser.FormatType(format))
	r := reader.NewReader(p)

	for _, file := range args {
		if len(args) > 1 {
			fmt.Printf("\n==> %s <==\n", file)
		}

		var entries []*parser.LogEntry
		var err error

		if parseTail > 0 {
			entries, err = r.Tail(file, parseTail)
		} else {
			entries, err = r.ReadFile(file)
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка чтения %s: %v\n", file, err)
			continue
		}

		if parseHead > 0 && len(entries) > parseHead {
			entries = entries[:parseHead]
		}

		for _, entry := range entries {
			printParsedEntry(entry)
		}
	}

	return nil
}

func printParsedEntry(entry *parser.LogEntry) {
	if parseRaw {
		if parseShowLine {
			fmt.Printf("%d: %s\n", entry.LineNumber, entry.Raw)
		} else {
			fmt.Println(entry.Raw)
		}
		return
	}

	// Форматированный вывод
	var output string

	if parseShowLine {
		output += fmt.Sprintf("\033[90m%5d\033[0m ", entry.LineNumber)
	}

	// Время
	if !entry.Timestamp.IsZero() {
		output += fmt.Sprintf("\033[33m%s\033[0m ", entry.Timestamp.Format("2006-01-02 15:04:05"))
	}

	// Уровень
	if entry.Level != "" {
		color := getLevelColor(entry.Level)
		output += fmt.Sprintf("[%s%-5s\033[0m] ", color, entry.Level)
	}

	// HTTP статус
	if entry.StatusCode > 0 {
		statusColor := getStatusColor(entry.StatusCode)
		output += fmt.Sprintf("%s%d\033[0m ", statusColor, entry.StatusCode)
	}

	// Метод и путь
	if entry.Method != "" {
		output += fmt.Sprintf("\033[36m%-7s\033[0m ", entry.Method)
	}
	if entry.Path != "" {
		output += fmt.Sprintf("\033[34m%s\033[0m ", entry.Path)
	}

	// IP
	if entry.IP != "" {
		output += fmt.Sprintf("\033[35m%s\033[0m ", entry.IP)
	}

	// Хост
	if entry.Host != "" && entry.IP == "" {
		output += fmt.Sprintf("\033[35m%s\033[0m ", entry.Host)
	}

	// Сообщение (если нет пути)
	if entry.Path == "" && entry.Message != "" {
		output += entry.Message
	}

	// Размер
	if entry.BytesSent > 0 {
		output += fmt.Sprintf(" \033[90m(%d bytes)\033[0m", entry.BytesSent)
	}

	fmt.Println(output)
}

func getStatusColor(code int) string {
	switch {
	case code >= 500:
		return "\033[31m" // красный
	case code >= 400:
		return "\033[33m" // желтый
	case code >= 300:
		return "\033[36m" // голубой
	case code >= 200:
		return "\033[32m" // зеленый
	default:
		return ""
	}
}

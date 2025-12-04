package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"loganalyzer/elastic"
	"loganalyzer/parser"
	"loganalyzer/reader"
)

var esCmd = &cobra.Command{
	Use:   "es",
	Short: "Команды для работы с Elasticsearch",
	Long:  "Индексация и поиск логов в Elasticsearch",
}

var esIndexCmd = &cobra.Command{
	Use:   "index [files...]",
	Short: "Индексировать логи в Elasticsearch",
	Long: `Индексация лог-файлов в Elasticsearch.

Примеры:
  loganalyzer es index access.log
  loganalyzer es index --url http://localhost:9200 --index logs-2024 *.log`,
	Args: cobra.MinimumNArgs(1),
	RunE: runESIndex,
}

var esSearchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Поиск в Elasticsearch",
	Long: `Поиск по индексированным логам в Elasticsearch.

Примеры:
  loganalyzer es search "error"
  loganalyzer es search --level error --from -1h "timeout"`,
	Args: cobra.MinimumNArgs(1),
	RunE: runESSearch,
}

var (
	esURL      string
	esIndex    string
	esUsername string
	esPassword string
	esBulkSize int
	
	// Для поиска
	esFrom   string
	esTo     string
	esLevel  string
	esHost   string
	esIP     string
	esStatus int
	esSize   int
)

func init() {
	rootCmd.AddCommand(esCmd)
	esCmd.AddCommand(esIndexCmd)
	esCmd.AddCommand(esSearchCmd)

	// Общие флаги
	esCmd.PersistentFlags().StringVar(&esURL, "url", "http://localhost:9200", "URL Elasticsearch")
	esCmd.PersistentFlags().StringVar(&esIndex, "index", "logs", "Имя индекса")
	esCmd.PersistentFlags().StringVar(&esUsername, "user", "", "Имя пользователя")
	esCmd.PersistentFlags().StringVar(&esPassword, "password", "", "Пароль")

	// Флаги индексации
	esIndexCmd.Flags().IntVar(&esBulkSize, "bulk-size", 1000, "Размер пакета для bulk индексации")

	// Флаги поиска
	esSearchCmd.Flags().StringVar(&esFrom, "from", "", "Начальное время")
	esSearchCmd.Flags().StringVar(&esTo, "to", "", "Конечное время")
	esSearchCmd.Flags().StringVar(&esLevel, "level", "", "Уровень логирования")
	esSearchCmd.Flags().StringVar(&esHost, "host", "", "Хост")
	esSearchCmd.Flags().StringVar(&esIP, "ip", "", "IP адрес")
	esSearchCmd.Flags().IntVar(&esStatus, "status", 0, "HTTP статус код")
	esSearchCmd.Flags().IntVar(&esSize, "size", 100, "Количество результатов")
}

func runESIndex(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Создаем клиент ES
	client, err := elastic.NewClient(elastic.Config{
		Addresses: []string{esURL},
		Username:  esUsername,
		Password:  esPassword,
		IndexName: esIndex,
	})
	if err != nil {
		return err
	}

	// Проверяем соединение
	if err := client.Ping(ctx); err != nil {
		return fmt.Errorf("не удалось подключиться к Elasticsearch: %w", err)
	}

	fmt.Println("Подключено к Elasticsearch")

	// Создаем индекс
	if err := client.CreateIndex(ctx); err != nil {
		return err
	}

	format, _ := cmd.Flags().GetString("format")
	p := parser.GetParser(parser.FormatType(format))
	r := reader.NewReader(p)

	totalIndexed := 0
	var batch []*parser.LogEntry

	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := client.BulkIndex(ctx, batch); err != nil {
			return err
		}
		totalIndexed += len(batch)
		fmt.Printf("\rИндексировано: %d записей", totalIndexed)
		batch = batch[:0]
		return nil
	}

	for _, file := range args {
		fmt.Printf("\nОбработка %s...\n", file)

		err := r.StreamFile(file, func(entry *parser.LogEntry) error {
			entry.Source = file
			batch = append(batch, entry)

			if len(batch) >= esBulkSize {
				return flush()
			}
			return nil
		})

		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка обработки %s: %v\n", file, err)
			continue
		}
	}

	// Финальный flush
	if err := flush(); err != nil {
		return err
	}

	// Обновляем индекс
	client.Refresh(ctx)

	fmt.Printf("\n\nГотово! Всего индексировано: %d записей\n", totalIndexed)
	return nil
}

func runESSearch(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	client, err := elastic.NewClient(elastic.Config{
		Addresses: []string{esURL},
		Username:  esUsername,
		Password:  esPassword,
		IndexName: esIndex,
	})
	if err != nil {
		return err
	}

	if err := client.Ping(ctx); err != nil {
		return fmt.Errorf("не удалось подключиться к Elasticsearch: %w", err)
	}

	query := elastic.SearchQuery{
		Query:  args[0],
		Level:  esLevel,
		Host:   esHost,
		IP:     esIP,
		Size:   esSize,
	}

	if esStatus != 0 {
		query.Status = &esStatus
	}

	if esFrom != "" {
		t, err := parseTime(esFrom)
		if err != nil {
			return fmt.Errorf("ошибка парсинга времени from: %w", err)
		}
		query.From = t
	}

	if esTo != "" {
		t, err := parseTime(esTo)
		if err != nil {
			return fmt.Errorf("ошибка парсинга времени to: %w", err)
		}
		query.To = t
	}

	result, err := client.Search(ctx, query)
	if err != nil {
		return err
	}

	fmt.Printf("Найдено: %d результатов\n\n", result.Total)

	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()

	for _, entry := range result.Entries {
		if !entry.Timestamp.IsZero() {
			fmt.Fprintf(w, "\033[33m%s\033[0m ", entry.Timestamp.Format("2006-01-02 15:04:05"))
		}
		if entry.Level != "" {
			levelColor := getLevelColor(entry.Level)
			fmt.Fprintf(w, "[%s%s\033[0m] ", levelColor, entry.Level)
		}
		if entry.Host != "" {
			fmt.Fprintf(w, "\033[36m%s\033[0m ", entry.Host)
		}
		fmt.Fprintf(w, "%s\n", entry.Message)
	}

	return nil
}

func parseTime(s string) (*time.Time, error) {
	// Попробуем относительное время
	if s[0] == '-' || s[0] == '+' {
		d, err := time.ParseDuration(s)
		if err != nil {
			return nil, err
		}
		t := time.Now().Add(d)
		return &t, nil
	}

	// RFC3339
	t, err := time.Parse(time.RFC3339, s)
	if err == nil {
		return &t, nil
	}

	// Другие форматы
	formats := []string{
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}

	for _, format := range formats {
		t, err := time.Parse(format, s)
		if err == nil {
			return &t, nil
		}
	}

	return nil, fmt.Errorf("неизвестный формат времени: %s", s)
}

func getLevelColor(level string) string {
	switch level {
	case "error", "fatal", "critical":
		return "\033[31m" // красный
	case "warn", "warning":
		return "\033[33m" // желтый
	case "info", "notice":
		return "\033[32m" // зеленый
	case "debug", "trace":
		return "\033[34m" // синий
	default:
		return ""
	}
}

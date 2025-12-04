package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "loganalyzer",
	Short: "CLI инструмент для анализа лог-файлов",
	Long: `Log Analysis Tool - быстрый CLI инструмент для анализа лог-файлов.

Возможности:
  - Парсинг различных форматов логов (nginx, apache, syslog, json)
  - Поиск по регулярным выражениям
  - Агрегация и статистика
  - Фильтрация по времени
  - Экспорт в JSON/CSV
  - Интеграция с Elasticsearch`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringP("format", "f", "auto", "Формат логов: nginx, apache, syslog, json, auto")
	rootCmd.PersistentFlags().StringP("output", "o", "", "Файл для вывода результатов")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Подробный вывод")
}

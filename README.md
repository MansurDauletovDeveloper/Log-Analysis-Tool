# Log Analysis Tool

Быстрый CLI инструмент для анализа и поиска по лог-файлам. Написан на Go для максимальной производительности.

## Возможности

- 📝 **Парсинг различных форматов логов**: nginx, apache, syslog, JSON
- 🔍 **Поиск по регулярным выражениям** с подсветкой совпадений
- 📊 **Агрегация и статистика**: топ путей, IP, User-Agent, статус-коды
- ⏱️ **Фильтрация по времени**: абсолютные и относительные временные диапазоны
- 💾 **Экспорт в JSON/CSV**: удобный вывод для дальнейшей обработки
- 🔌 **Интеграция с Elasticsearch**: индексация и поиск в ES

## Установка

```bash
go build -o loganalyzer .
```

## Использование

### Парсинг логов

```bash
# Автоопределение формата
loganalyzer parse access.log

# Указание формата явно
loganalyzer parse -f nginx access.log

# Последние 100 строк
loganalyzer parse --tail 100 access.log

# С номерами строк
loganalyzer parse -n access.log
```

### Поиск

```bash
# Простой поиск
loganalyzer search "error" access.log

# Поиск без учета регистра
loganalyzer search -i "warning|error" access.log

# Поиск в определенных полях
loganalyzer search --field ip "192.168.1.*" nginx.log

# С фильтрацией по времени
loganalyzer search --from "-1h" "error" access.log

# Только количество совпадений
loganalyzer search -c "error" access.log

# Экспорт результатов
loganalyzer search "error" access.log --json > errors.json
loganalyzer search "error" access.log --csv errors.csv
```

### Статистика

```bash
# Базовая статистика
loganalyzer stats access.log

# Топ 20 путей
loganalyzer stats --top 20 access.log

# Экспорт статистики в JSON
loganalyzer stats --json access.log > stats.json
```

### Экспорт

```bash
# Экспорт в JSON
loganalyzer export --json access.log > logs.json

# Экспорт в CSV
loganalyzer export --csv logs.csv access.log

# Экспорт с фильтрацией
loganalyzer export --from "-1h" --errors --csv errors.csv access.log
```

### Elasticsearch

```bash
# Индексация логов
loganalyzer es index --url http://localhost:9200 --index logs access.log

# Поиск в Elasticsearch
loganalyzer es search "error"

# Поиск с фильтрами
loganalyzer es search --level error --from "-1h" "timeout"
```

## Поддерживаемые форматы

### Nginx Combined

```
192.168.1.1 - - [10/Dec/2024:13:55:36 +0000] "GET /api/users HTTP/1.1" 200 1234 "http://example.com" "Mozilla/5.0..."
```

### Apache Combined

```
192.168.1.1 - frank [10/Dec/2024:13:55:36 -0700] "GET /index.html HTTP/1.0" 200 2326 "http://example.com" "Mozilla/5.0..."
```

### Syslog (RFC 3164 & RFC 5424)

```
Dec 10 13:55:36 hostname app[1234]: Error message here
<34>1 2024-12-10T13:55:36.123Z hostname app 1234 - - Error message
```

### JSON

```json
{"timestamp": "2024-12-10T13:55:36Z", "level": "error", "message": "Something failed", "service": "api"}
```

## Флаги

### Глобальные

| Флаг | Описание |
|------|----------|
| `-f, --format` | Формат логов: nginx, apache, syslog, json, auto |
| `-o, --output` | Файл для вывода результатов |
| `-v, --verbose` | Подробный вывод |

### Поиск

| Флаг | Описание |
|------|----------|
| `-i, --ignore-case` | Игнорировать регистр |
| `-v, --invert` | Инвертировать совпадение |
| `--field` | Поля для поиска (message, ip, path, ...) |
| `--from` | Начальное время |
| `--to` | Конечное время |
| `-c, --count` | Только количество совпадений |
| `--json` | Вывод в формате JSON |
| `--csv` | Экспорт в CSV файл |

### Статистика

| Флаг | Описание |
|------|----------|
| `--top` | Количество топ записей (по умолчанию 10) |
| `--json` | Вывод в формате JSON |
| `--csv` | Экспорт в CSV файл |

### Elasticsearch

| Флаг | Описание |
|------|----------|
| `--url` | URL Elasticsearch (по умолчанию http://localhost:9200) |
| `--index` | Имя индекса (по умолчанию logs) |
| `--user` | Имя пользователя |
| `--password` | Пароль |
| `--bulk-size` | Размер пакета для индексации (по умолчанию 1000) |

## Примеры

### Анализ ошибок за последний час

```bash
loganalyzer search --from "-1h" --level error syslog.log
```

### Топ IP с ошибками 5xx

```bash
loganalyzer search --status 500-599 access.log | sort | uniq -c | sort -rn | head -20
```

### Мониторинг в реальном времени

```bash
tail -f access.log | loganalyzer search "error"
```

### Агрегация логов с нескольких серверов

```bash
loganalyzer stats /var/log/nginx/*.log --json > combined_stats.json
```

## Лицензия

MIT

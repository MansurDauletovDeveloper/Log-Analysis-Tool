package elastic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"

	"loganalyzer/parser"
)

// Client клиент для работы с Elasticsearch
type Client struct {
	es        *elasticsearch.Client
	indexName string
}

// Config конфигурация подключения к Elasticsearch
type Config struct {
	Addresses []string
	Username  string
	Password  string
	IndexName string
	CloudID   string
	APIKey    string
}

// NewClient создает новый клиент Elasticsearch
func NewClient(cfg Config) (*Client, error) {
	esConfig := elasticsearch.Config{
		Addresses: cfg.Addresses,
		Username:  cfg.Username,
		Password:  cfg.Password,
	}

	if cfg.CloudID != "" {
		esConfig.CloudID = cfg.CloudID
	}

	if cfg.APIKey != "" {
		esConfig.APIKey = cfg.APIKey
	}

	es, err := elasticsearch.NewClient(esConfig)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания клиента ES: %w", err)
	}

	indexName := cfg.IndexName
	if indexName == "" {
		indexName = "logs"
	}

	return &Client{
		es:        es,
		indexName: indexName,
	}, nil
}

// Ping проверяет соединение с Elasticsearch
func (c *Client) Ping(ctx context.Context) error {
	res, err := c.es.Ping(c.es.Ping.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("ошибка ping ES: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("ошибка ping ES: %s", res.String())
	}

	return nil
}

// CreateIndex создает индекс с маппингом для логов
func (c *Client) CreateIndex(ctx context.Context) error {
	mapping := `{
		"settings": {
			"number_of_shards": 1,
			"number_of_replicas": 0
		},
		"mappings": {
			"properties": {
				"timestamp": { "type": "date" },
				"level": { "type": "keyword" },
				"message": { "type": "text" },
				"source": { "type": "keyword" },
				"host": { "type": "keyword" },
				"method": { "type": "keyword" },
				"path": { "type": "text", "fields": { "keyword": { "type": "keyword" } } },
				"status_code": { "type": "integer" },
				"bytes_sent": { "type": "long" },
				"user_agent": { "type": "text" },
				"ip": { "type": "ip" },
				"referer": { "type": "text" },
				"format": { "type": "keyword" },
				"line_number": { "type": "integer" },
				"raw": { "type": "text" }
			}
		}
	}`

	res, err := c.es.Indices.Create(
		c.indexName,
		c.es.Indices.Create.WithContext(ctx),
		c.es.Indices.Create.WithBody(strings.NewReader(mapping)),
	)
	if err != nil {
		return fmt.Errorf("ошибка создания индекса: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		// Игнорируем ошибку если индекс уже существует
		if !strings.Contains(res.String(), "resource_already_exists_exception") {
			return fmt.Errorf("ошибка создания индекса: %s", res.String())
		}
	}

	return nil
}

// IndexEntry индексирует одну запись лога
func (c *Client) IndexEntry(ctx context.Context, entry *parser.LogEntry) error {
	doc, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	res, err := c.es.Index(
		c.indexName,
		bytes.NewReader(doc),
		c.es.Index.WithContext(ctx),
	)
	if err != nil {
		return fmt.Errorf("ошибка индексации: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("ошибка индексации: %s", res.String())
	}

	return nil
}

// BulkIndex индексирует пакет записей
func (c *Client) BulkIndex(ctx context.Context, entries []*parser.LogEntry) error {
	if len(entries) == 0 {
		return nil
	}

	var buf bytes.Buffer

	for _, entry := range entries {
		meta := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": c.indexName,
			},
		}
		
		metaBytes, err := json.Marshal(meta)
		if err != nil {
			return err
		}
		buf.Write(metaBytes)
		buf.WriteString("\n")

		docBytes, err := json.Marshal(entry)
		if err != nil {
			return err
		}
		buf.Write(docBytes)
		buf.WriteString("\n")
	}

	res, err := c.es.Bulk(
		bytes.NewReader(buf.Bytes()),
		c.es.Bulk.WithContext(ctx),
	)
	if err != nil {
		return fmt.Errorf("ошибка bulk индексации: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("ошибка bulk индексации: %s", res.String())
	}

	return nil
}

// SearchQuery параметры поиска
type SearchQuery struct {
	Query     string
	From      *time.Time
	To        *time.Time
	Level     string
	Host      string
	IP        string
	Status    *int
	Size      int
	From_     int
}

// SearchResult результат поиска
type SearchResult struct {
	Total   int64
	Entries []*parser.LogEntry
}

// Search выполняет поиск по индексу
func (c *Client) Search(ctx context.Context, q SearchQuery) (*SearchResult, error) {
	var must []map[string]interface{}

	// Текстовый поиск
	if q.Query != "" {
		must = append(must, map[string]interface{}{
			"query_string": map[string]interface{}{
				"query":            q.Query,
				"default_field":    "message",
				"analyze_wildcard": true,
			},
		})
	}

	// Фильтр по времени
	if q.From != nil || q.To != nil {
		rangeQuery := map[string]interface{}{}
		if q.From != nil {
			rangeQuery["gte"] = q.From.Format(time.RFC3339)
		}
		if q.To != nil {
			rangeQuery["lte"] = q.To.Format(time.RFC3339)
		}
		must = append(must, map[string]interface{}{
			"range": map[string]interface{}{
				"timestamp": rangeQuery,
			},
		})
	}

	// Фильтр по уровню
	if q.Level != "" {
		must = append(must, map[string]interface{}{
			"term": map[string]interface{}{
				"level": q.Level,
			},
		})
	}

	// Фильтр по хосту
	if q.Host != "" {
		must = append(must, map[string]interface{}{
			"term": map[string]interface{}{
				"host": q.Host,
			},
		})
	}

	// Фильтр по IP
	if q.IP != "" {
		must = append(must, map[string]interface{}{
			"term": map[string]interface{}{
				"ip": q.IP,
			},
		})
	}

	// Фильтр по статусу
	if q.Status != nil {
		must = append(must, map[string]interface{}{
			"term": map[string]interface{}{
				"status_code": *q.Status,
			},
		})
	}

	// Построение запроса
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": must,
			},
		},
		"sort": []map[string]interface{}{
			{"timestamp": map[string]interface{}{"order": "desc"}},
		},
	}

	if q.Size > 0 {
		query["size"] = q.Size
	} else {
		query["size"] = 100
	}

	if q.From_ > 0 {
		query["from"] = q.From_
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return nil, err
	}

	res, err := c.es.Search(
		c.es.Search.WithContext(ctx),
		c.es.Search.WithIndex(c.indexName),
		c.es.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, fmt.Errorf("ошибка поиска: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("ошибка поиска: %s", res.String())
	}

	var result struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				Source parser.LogEntry `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("ошибка декодирования: %w", err)
	}

	entries := make([]*parser.LogEntry, len(result.Hits.Hits))
	for i, hit := range result.Hits.Hits {
		entry := hit.Source
		entries[i] = &entry
	}

	return &SearchResult{
		Total:   result.Hits.Total.Value,
		Entries: entries,
	}, nil
}

// DeleteIndex удаляет индекс
func (c *Client) DeleteIndex(ctx context.Context) error {
	res, err := c.es.Indices.Delete(
		[]string{c.indexName},
		c.es.Indices.Delete.WithContext(ctx),
	)
	if err != nil {
		return fmt.Errorf("ошибка удаления индекса: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("ошибка удаления индекса: %s", res.String())
	}

	return nil
}

// Refresh обновляет индекс для немедленного поиска
func (c *Client) Refresh(ctx context.Context) error {
	res, err := c.es.Indices.Refresh(
		c.es.Indices.Refresh.WithContext(ctx),
		c.es.Indices.Refresh.WithIndex(c.indexName),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	return nil
}

// Suppress unused import warning
var _ = esapi.Response{}

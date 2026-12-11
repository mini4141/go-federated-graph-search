package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"

	"github.com/mini4141/go-federated-graph-search/internal/platform"
	"github.com/mini4141/go-federated-graph-search/services/catalogue/graph/model"
)

const indexName = "products"

// indexBody defines one index. The synonym filter reads analysis/synonyms.txt from the
// Elasticsearch config directory and is applied at search time only.
const indexBody = `{
  "settings": {
    "analysis": {
      "filter": {
        "product_synonyms": {"type": "synonym_graph", "synonyms_path": "analysis/synonyms.txt", "updateable": true}
      },
      "analyzer": {
        "product_index":  {"tokenizer": "standard", "filter": ["lowercase"]},
        "product_search": {"tokenizer": "standard", "filter": ["lowercase", "product_synonyms"]}
      }
    }
  },
  "mappings": {
    "properties": {
      "name":        {"type": "text", "analyzer": "product_index", "search_analyzer": "product_search"},
      "description": {"type": "text", "analyzer": "product_index", "search_analyzer": "product_search"},
      "category":    {"type": "keyword"}
    }
  }
}`

// ESStore stores and searches products in Elasticsearch.
type ESStore struct {
	es  *elasticsearch.Client
	log *slog.Logger
}

func NewESStore(url string, log *slog.Logger) (*ESStore, error) {
	es, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{url}})
	if err != nil {
		return nil, err
	}
	return &ESStore{es: es, log: log}, nil
}

// WaitReady blocks until the cluster answers, for up to 3 minutes.
func (s *ESStore) WaitReady(ctx context.Context) error {
	for i := 0; i < 90; i++ {
		res, err := s.es.Cluster.Health(s.es.Cluster.Health.WithContext(ctx), s.es.Cluster.Health.WithWaitForStatus("yellow"), s.es.Cluster.Health.WithTimeout(2*time.Second))
		if err == nil {
			_ = res.Body.Close()
			if !res.IsError() {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return fmt.Errorf("elasticsearch not ready")
}

// Setup creates the index when missing and indexes n demo products when it is empty.
func (s *ESStore) Setup(ctx context.Context, n int) error {
	res, err := s.es.Indices.Exists([]string{indexName}, s.es.Indices.Exists.WithContext(ctx))
	if err != nil {
		return err
	}
	_ = res.Body.Close()
	if res.StatusCode == 404 {
		cr, err := s.es.Indices.Create(indexName, s.es.Indices.Create.WithContext(ctx), s.es.Indices.Create.WithBody(strings.NewReader(indexBody)))
		if err != nil {
			return err
		}
		if err := checkRes(cr); err != nil {
			return fmt.Errorf("create index: %w", err)
		}
	}
	cnt, err := s.es.Count(s.es.Count.WithContext(ctx), s.es.Count.WithIndex(indexName))
	if err != nil {
		return err
	}
	var c struct {
		Count int `json:"count"`
	}
	if err := decode(cnt, &c); err != nil {
		return err
	}
	if c.Count >= n {
		return nil
	}
	var buf bytes.Buffer
	for _, p := range platform.Catalog(n) {
		fmt.Fprintf(&buf, `{"index":{"_index":%q,"_id":%q}}`+"\n", indexName, p.ID)
		doc, _ := json.Marshal(map[string]string{"name": p.Name, "description": p.Description, "category": p.Category})
		buf.Write(doc)
		buf.WriteByte('\n')
	}
	br, err := s.es.Bulk(&buf, s.es.Bulk.WithContext(ctx), s.es.Bulk.WithRefresh("true"))
	if err != nil {
		return err
	}
	if err := checkRes(br); err != nil {
		return fmt.Errorf("bulk: %w", err)
	}
	s.log.Info("indexed products", "count", n)
	return nil
}

type hit struct {
	ID     string  `json:"_id"`
	Score  float64 `json:"_score"`
	Source struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Category    string `json:"category"`
	} `json:"_source"`
}

func (h hit) product(withScore bool) *model.Product {
	p := &model.Product{ID: h.ID, Name: h.Source.Name, Description: h.Source.Description, Category: h.Source.Category}
	if withScore {
		score := h.Score
		p.Score = &score
	}
	return p
}

// Get returns one product, or nil when it does not exist.
func (s *ESStore) Get(ctx context.Context, id string) (*model.Product, error) {
	res, err := s.es.Get(indexName, id, s.es.Get.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	if res.StatusCode == 404 {
		_ = res.Body.Close()
		return nil, nil
	}
	var doc hit
	if err := decode(res, &doc); err != nil {
		return nil, err
	}
	return doc.product(false), nil
}

// SearchQuery is the one ranked query: name counts three times as much as the description.
func SearchQuery(q string, limit int) map[string]any {
	return map[string]any{
		"size": limit,
		"query": map[string]any{
			"multi_match": map[string]any{
				"query":  q,
				"fields": []string{"name^3", "description"},
			},
		},
	}
}

// Search returns products ranked by relevance.
func (s *ESStore) Search(ctx context.Context, q string, limit int) ([]*model.Product, error) {
	body, _ := json.Marshal(SearchQuery(q, limit))
	s.log.Info("es query", "query", string(body))
	res, err := s.es.Search(s.es.Search.WithContext(ctx), s.es.Search.WithIndex(indexName), s.es.Search.WithBody(bytes.NewReader(body)))
	if err != nil {
		return nil, err
	}
	var out struct {
		Hits struct {
			Hits []hit `json:"hits"`
		} `json:"hits"`
	}
	if err := decode(res, &out); err != nil {
		return nil, err
	}
	products := make([]*model.Product, 0, len(out.Hits.Hits))
	for _, h := range out.Hits.Hits {
		products = append(products, h.product(true))
	}
	return products, nil
}

func checkRes(res *esapi.Response) error {
	if res.IsError() {
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return fmt.Errorf("%s: %s", res.Status(), b)
	}
	return nil
}

func decode(res *esapi.Response, v any) error {
	if err := checkRes(res); err != nil {
		return err
	}
	defer res.Body.Close()
	return json.NewDecoder(res.Body).Decode(v)
}

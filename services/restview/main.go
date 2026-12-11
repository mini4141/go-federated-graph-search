// Command restview serves GET /products/{id}, the REST view described in openapi/openapi.yaml.
// It asks the federation router for one GraphQL query, so REST and GraphQL always agree.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/mini4141/go-federated-graph-search/internal/platform"
)

const query = `query($id: ID!) { product(id: $id) { id name description category stock price { amount currency } available } }`

type product struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Stock       int    `json:"stock"`
	Price       struct {
		Amount   float64 `json:"amount"`
		Currency string  `json:"currency"`
	} `json:"price"`
	Available bool `json:"available"`
}

type graphResponse struct {
	Data struct {
		Product *product `json:"product"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func fetch(ctx context.Context, client *http.Client, routerURL, id string) (*product, error) {
	body, _ := json.Marshal(map[string]any{"query": query, "variables": map[string]string{"id": id}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, routerURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var gr graphResponse
	if err := json.NewDecoder(resp.Body).Decode(&gr); err != nil {
		return nil, err
	}
	if len(gr.Errors) > 0 && gr.Data.Product == nil {
		return nil, fmt.Errorf("%s", gr.Errors[0].Message)
	}
	return gr.Data.Product, nil
}

func handler(routerURL string) http.Handler {
	client := &http.Client{Timeout: 10 * time.Second}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /products/{id}", func(w http.ResponseWriter, r *http.Request) {
		p, err := fetch(r.Context(), client, routerURL, r.PathValue("id"))
		w.Header().Set("Content-Type", "application/json")
		switch {
		case err != nil:
			w.WriteHeader(http.StatusBadGateway)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		case p == nil:
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "product not found"})
		default:
			_ = json.NewEncoder(w).Encode(p)
		}
	})
	return mux
}

func main() {
	log := platform.Logger("restview")
	if err := platform.Serve(context.Background(), log, platform.Env("HTTP_ADDR", ":8080"), handler(platform.Env("ROUTER_URL", "http://router:4000/"))); err != nil {
		log.Error("http", "err", err)
		os.Exit(1)
	}
}

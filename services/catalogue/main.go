// Command catalogue serves the catalogue GraphQL subgraph backed by Elasticsearch.
package main

import (
	"context"
	"net/http"
	"os"
	"strconv"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"

	"github.com/mini4141/go-federated-graph-search/internal/platform"
	"github.com/mini4141/go-federated-graph-search/services/catalogue/graph"
)

func main() {
	log := platform.Logger("catalogue")
	ctx := context.Background()

	store, err := NewESStore(platform.Env("ES_URL", "http://elasticsearch:9200"), log)
	if err != nil {
		log.Error("elasticsearch client", "err", err)
		os.Exit(1)
	}
	size, _ := strconv.Atoi(platform.Env("CATALOGUE_SIZE", "500"))
	if err := store.WaitReady(ctx); err != nil {
		log.Error("elasticsearch", "err", err)
		os.Exit(1)
	}
	if err := store.Setup(ctx, size); err != nil {
		log.Error("setup index", "err", err)
		os.Exit(1)
	}

	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{Products: store}}))
	srv.AddTransport(transport.POST{})
	mux := http.NewServeMux()
	mux.Handle("POST /query", srv)
	if err := platform.Serve(ctx, log, platform.Env("HTTP_ADDR", ":8080"), mux); err != nil {
		log.Error("http", "err", err)
		os.Exit(1)
	}
}

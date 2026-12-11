// Command pricing serves the pricing GraphQL subgraph and calls inventory over gRPC.
package main

import (
	"context"
	"net/http"
	"os"
	"strconv"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/mini4141/go-federated-graph-search/internal/platform"
	"github.com/mini4141/go-federated-graph-search/services/pricing/graph"
)

func main() {
	log := platform.Logger("pricing")
	ctx := context.Background()

	pool, err := platform.ConnectPG(ctx, platform.Env("DATABASE_URL", ""))
	if err != nil {
		log.Error("database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	store := NewPGStore(pool)
	size, _ := strconv.Atoi(platform.Env("CATALOGUE_SIZE", "500"))
	if err := store.Migrate(ctx, size); err != nil {
		log.Error("migrate", "err", err)
		os.Exit(1)
	}

	conn, err := grpc.NewClient(platform.Env("INVENTORY_GRPC_ADDR", "inventory:9090"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Error("grpc client", "err", err)
		os.Exit(1)
	}
	defer conn.Close()

	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{Prices: store, Stock: newGRPCAvailability(conn)}}))
	srv.AddTransport(transport.POST{})
	mux := http.NewServeMux()
	mux.Handle("POST /query", srv)
	if err := platform.Serve(ctx, log, platform.Env("HTTP_ADDR", ":8080"), mux); err != nil {
		log.Error("http", "err", err)
		os.Exit(1)
	}
}

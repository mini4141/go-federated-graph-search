// Command inventory serves the inventory GraphQL subgraph and the Inventory gRPC API.
package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"strconv"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"google.golang.org/grpc"

	inventoryv1 "github.com/mini4141/go-federated-graph-search/gen/inventory/v1"
	"github.com/mini4141/go-federated-graph-search/internal/platform"
	"github.com/mini4141/go-federated-graph-search/services/inventory/graph"
)

func main() {
	log := platform.Logger("inventory")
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

	lis, err := net.Listen("tcp", platform.Env("GRPC_ADDR", ":9090"))
	if err != nil {
		log.Error("grpc listen", "err", err)
		os.Exit(1)
	}
	gs := grpc.NewServer()
	inventoryv1.RegisterInventoryServiceServer(gs, &grpcServer{store: store})
	go func() {
		log.Info("grpc listening", "addr", lis.Addr().String())
		if err := gs.Serve(lis); err != nil {
			log.Error("grpc", "err", err)
		}
	}()
	defer gs.GracefulStop()

	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{Store: store}}))
	srv.AddTransport(transport.POST{})
	mux := http.NewServeMux()
	mux.Handle("POST /query", srv)
	if err := platform.Serve(ctx, log, platform.Env("HTTP_ADDR", ":8080"), mux); err != nil {
		log.Error("http", "err", err)
		os.Exit(1)
	}
}

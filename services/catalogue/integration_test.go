//go:build integration

package main

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// One happy path: index 500 products, then a synonym query ("couch") must rank a sofa first.
func TestSynonymSearch(t *testing.T) {
	ctx := context.Background()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		Started: true,
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "docker.elastic.co/elasticsearch/elasticsearch:8.17.4",
			ExposedPorts: []string{"9200/tcp"},
			Env: map[string]string{
				"discovery.type": "single-node", "xpack.security.enabled": "false", "ES_JAVA_OPTS": "-Xms512m -Xmx512m",
			},
			Files: []testcontainers.ContainerFile{{
				HostFilePath:      "../../config/synonyms.txt",
				ContainerFilePath: "/usr/share/elasticsearch/config/analysis/synonyms.txt",
				FileMode:          0o644,
			}},
			WaitingFor: wait.ForHTTP("/_cluster/health").WithPort("9200/tcp").WithStartupTimeout(3 * time.Minute),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(c) })
	url, err := c.PortEndpoint(ctx, "9200/tcp", "http")
	if err != nil {
		t.Fatal(err)
	}

	store, err := NewESStore(url, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.WaitReady(ctx); err != nil {
		t.Fatal(err)
	}
	if err := store.Setup(ctx, 500); err != nil {
		t.Fatal(err)
	}
	hits, err := store.Search(ctx, "couch", 5)
	if err != nil || len(hits) == 0 || !strings.Contains(hits[0].Name, "Sofa") || hits[0].Score == nil {
		t.Fatalf("got %v, %v", hits, err)
	}
	one, err := store.Get(ctx, "p0001")
	if err != nil || one == nil || one.Name != "Compact Sofa" {
		t.Fatalf("got %v, %v", one, err)
	}
}

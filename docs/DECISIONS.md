# Decisions

- 2026-12-11 Go toolchain is the installed 1.27 (go.mod says `go 1.26.0`, the minimum gqlgen 0.17.98 and its dependencies need), not 1.23: older Go cannot build the current gqlgen. Docker builds use `golang:1.27-alpine`.
- 2026-12-11 Federation gateway is Apollo Router (official image `ghcr.io/apollographql/router:v2.1.3`, free to run without a graph key). A Go gateway would need a federation query planner that does not exist as a maintained library. The supergraph is composed from the three subgraph schemas by `@apollo/composition` (`gateway/compose.mjs`), so composition needs only Node and runs in CI. `rover` was not installed: it downloads its composition plugin at run time.
- 2026-12-11 One Go module for all services (`services/<name>`), one Dockerfile with `--build-arg SERVICE`. Reason: shared helpers, one `go.sum`, one CI build.
- 2026-12-11 Generated code (`gen/` from buf, `services/*/graph/generated.go` from gqlgen) is committed so CI and the Docker build need no generators.
- 2026-12-11 Subgraph URLs in the supergraph use the in-cluster service names (`http://catalogue:8080/query`). The same names exist in Docker Compose, kind and AKS, so one supergraph file serves all three.
- 2026-12-11 Schema and demo data are created by the services on start (idempotent `CREATE TABLE IF NOT EXISTS`, seed when empty). Reason: no separate migration job, the "index 500 products" step happens in the catalogue service.
- 2026-12-11 inventory and pricing share one PostgreSQL database (`fedgraph`) with separate tables, to keep the cloud footprint to one small server.
- 2026-12-11 The synonym file is `config/synonyms.txt`, mounted into the Elasticsearch config directory (compose volume, Helm ConfigMap, Testcontainers file). It is used by a `synonym_graph` filter in the search analyzer only.
- 2026-12-11 The REST view is a fifth small service (`services/restview`) that runs one GraphQL query through the router, so REST and the graph cannot disagree. It is not a subgraph.
- 2026-12-11 OpenAPI is linted with Spectral (`@stoplight/spectral-cli`, installed into the gitignored `.local/lint`). Reason: no Go-native linter covers OpenAPI 3.0 rules as well.
- 2026-12-11 Screenshots of logs are rendered from the saved log files with headless Google Chrome via `playwright-core` (installed under gitignored `.local/pw`). Reason: reproducible, no browser download.
- 2026-12-11 AKS node size `Standard_FX2ms_v2` instead of `Standard_B2ms`: this subscription only allows FX-series and very large sizes for AKS in southeastasia (found in an earlier project). PostgreSQL SKU is tried in a fixed order by `scripts/deploy.sh` because `B_Standard_B1ms` is refused here.
- 2026-12-11 Elasticsearch on AKS is one pod with an `emptyDir` volume and a 512 MB heap, security off, no public service (only the router and REST view get a LoadBalancer). The demo data is re-indexed by the catalogue service on start.

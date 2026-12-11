# go-federated-graph-search

[![ci](https://github.com/mini4141/go-federated-graph-search/actions/workflows/ci.yml/badge.svg)](https://github.com/mini4141/go-federated-graph-search/actions/workflows/ci.yml)

A product graph for a marketplace. Three Go subgraphs (catalogue, inventory, pricing) are composed by a GraphQL federation gateway. Pricing asks inventory for availability over gRPC, a REST view is described in OpenAPI, and Elasticsearch ranks catalogue search with a synonym file. Everything runs on Kubernetes (kind locally, AKS in Azure) with Terraform and GitHub Actions.

The one behaviour to look at: **a single GraphQL query is planned across three services** and returns products with search score, stock and price.

```mermaid
flowchart LR
  C[Client] --> GW[Apollo Router gateway]
  GW --> CA[catalogue subgraph]
  GW --> IN[inventory subgraph]
  GW --> PR[pricing subgraph]
  CA --> ES[(Elasticsearch)]
  IN --> PG[(PostgreSQL)]
  PR --> PG
  PR -->|gRPC| IN
  C --> RE[REST view, OpenAPI]
  RE --> GW
```

## Quickstart

Needs Docker Desktop, Go, Node, and bash.

```bash
bash scripts/dev-up.sh        # builds and starts everything, seeds 500 products
bash scripts/seed.sh          # prints the seeded counts
curl -s localhost:4000/ -H 'content-type: application/json' \
  -d '{"query":"{ search(q: \"couch\", limit: 3) { id name score stock price { amount currency } available } }"}'
curl -s localhost:8081/products/p0001     # the REST view
bash scripts/test-all.sh      # unit, Testcontainers, supergraph, buf, OpenAPI, Helm
bash scripts/dev-down.sh
```

Ports: router 4000, REST view 8081, Elasticsearch 9200, inventory gRPC 9090.

## Layout

| Path | What |
|---|---|
| `services/catalogue`, `inventory`, `pricing` | gqlgen subgraphs (entity key `Product.id`) |
| `services/restview` | `GET /products/{id}`, one GraphQL call through the gateway |
| `gateway/` | router config and the supergraph composition script; `supergraph.graphql` is committed |
| `proto/`, `gen/` | Protobuf (buf) and generated Go |
| `openapi/` | REST spec |
| `charts/fedgraph` | Helm chart |
| `infra/` | Terraform (azurerm) |

## Cloud (Azure)

```bash
bash scripts/deploy.sh     # Terraform, push to ACR, Helm on AKS
bash scripts/capture-proof.sh phase2
bash scripts/destroy.sh && bash scripts/verify-destroyed.sh
```

Needs `az login`. Resources live in `rg-go-federated-graph-search` and are tagged `Ephemeral=true`.

## More

- Proof of every feature: [proof/README.md](proof/README.md)
- Write-up: [docs/PORTFOLIO.md](docs/PORTFOLIO.md) (added in the last phase)
- Decisions: [docs/DECISIONS.md](docs/DECISIONS.md), AI usage: [docs/AI_USAGE.md](docs/AI_USAGE.md)

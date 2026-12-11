# SPECS.md: Go Federated Graph and Search

## 1. Summary

A product graph for a marketplace. Catalogue, inventory and pricing are separate Go services that each own part of a product. A federation gateway composes their GraphQL schemas, a REST and OpenAPI view serves partners, and Elasticsearch ranks search results. Everything runs on Kubernetes with CI and Terraform.

**Demo story:**
1. Start the stack and index 500 products.
2. Run one federated GraphQL query across the three subgraphs.
3. Show the gateway query plan.
4. Run a ranked search with a synonym.
5. Call the OpenAPI REST view and lint the spec.
6. Repeat on AKS.

## 2. Requirement coverage matrix

Each row is a requirement found in the mapped jobs, in generic words (no company names). `Covered by` points to code or config. `Proof` points to a file in `proof/`.

| Requirement | Covered by | Proof |
|---|---|---|
| Go microservices | `services/*` | `logs/tests-go.txt` |
| GraphQL federation, supergraph | `gateway/`, `supergraph.graphql` | `screenshots/01-graphql.png` |
| gRPC services | `proto/` | `logs/grpc-call.txt` |
| OpenAPI documented REST | `openapi/` | `logs/openapi-lint.txt` |
| Elasticsearch search | `services/catalogue` | `logs/es-query.txt` |
| PostgreSQL | `services/inventory`, `pricing` | `logs/tests-go.txt` |
| Kubernetes and Helm | `charts/` | `logs/helm-lint.txt` |
| CI/CD | `.github/workflows` | `screenshots/02-ci.png` |
| Terraform on the cloud (GKE mapped to AKS) | `infra/` | `phase2-cloud/resources.txt` |

Mapped jobs (internal, kept out of the repo): 7, 18. Headline items: Go microservices, GraphQL federation, gRPC, OpenAPI, Elasticsearch, Kubernetes.

## 3. Architecture

```mermaid
flowchart LR
  C[Client] --> GW[Federation gateway]
  GW --> CA[catalogue subgraph]
  GW --> IN[inventory subgraph]
  GW --> PR[pricing subgraph]
  CA --> ES[(Elasticsearch)]
  IN --> PG[(PostgreSQL)]
  PR --> PG
  PR -->|gRPC| IN
  C --> RE[REST OpenAPI view]
  RE --> GW
```

## 4. Repository layout

```
services/catalogue  inventory  pricing
gateway/          federation gateway and supergraph
proto/            Protobuf (buf)
openapi/          REST specs
charts/           Helm
infra/            Terraform
scripts/  docs/  tests/  proof/
```

## 5. Features (end-to-end)

### F1: Subgraphs
- Catalogue, inventory and pricing each expose a gqlgen subgraph with an entity key `Product.id`.
- **Accept:** each subgraph answers its own query.

### F2: Federation gateway
- The gateway composes the supergraph and plans a query across the three subgraphs.
- **Accept:** one query returns name, stock and price for a product.

### F3: Search
- Catalogue indexes 500 products in Elasticsearch; `search(q)` returns ranked ids that the graph resolves.
- **Accept:** a synonym query returns the expected top product.

### F4: gRPC and REST
- Pricing asks inventory for availability over gRPC; a REST view `GET /products/{id}` is described in OpenAPI.
- **Accept:** the REST view returns the same data as the graph.

## 6. Data model

- `stock(product_id, qty)` and `price(product_id, amount, currency)` in PostgreSQL
- `products` documents in Elasticsearch

## 7. Interfaces

- **GraphQL:** `product(id)`, `search(q)`
- **gRPC:** `Inventory.Availability`
- **REST (OpenAPI):** `GET /products/{id}`

## 8. Test plan

| Layer | Test |
|---|---|
| Unit | Go tests for resolvers |
| Integration | Testcontainers: Elasticsearch and Postgres; one test per feature |
| Contract | supergraph composition check, `buf lint`, OpenAPI lint |
| Chart | `helm lint` |

## 9. Phase 1: Local

Docker Compose runs Elasticsearch, PostgreSQL and the services; kind runs the Helm chart once.

- [ ] `tests/`: Go and integration reports
- [ ] `logs/`: query plan, ES query, gRPC call, lint output
- [ ] `screenshots/01-graphql.png`, `02-ci.png`

## 10. Phase 2: Cloud (Azure)

| Local | Azure |
|---|---|
| PostgreSQL | Azure Database for PostgreSQL Flexible Server |
| Elasticsearch | single-node pod on AKS |
| kind | AKS |
| local registry | ACR |

`scripts/deploy.sh`:
1. `terraform apply` creates the group, AKS, ACR, Postgres and Key Vault.
2. Build, push and `helm upgrade --install`.
3. Run migrations and index the products.
4. Run the federated query and search against the public IP.

- [ ] `screenshots/01-cloud-graphql.png`
- [ ] `logs/cloud-query.txt`, `resources.txt`

## 11. Phase 3: Destroy

`destroy.sh` removes LoadBalancer services, scales workloads to 0 and empties ACR, then deletes the resource group. `verify-destroyed.sh` checks for no AKS, Postgres or ACR.

## 12. Out of scope

No auth, no subscriptions, no write mutations beyond seeding, no multi-region.

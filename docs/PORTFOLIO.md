# Go Federated Graph and Search

## The problem

A marketplace keeps product data in several places: descriptions in a search index, stock in one database, prices in another. Clients should not know that. They should ask one question and get one answer, and teams should be able to ship their part of the data on their own.

This project builds that as a small but complete system: three Go services each own part of a `Product`, a federation gateway joins them into one GraphQL graph, Elasticsearch ranks search results (with synonyms), a documented REST view serves partners, and everything runs on Kubernetes with CI and Terraform.

The behaviour to look at: **one GraphQL query, planned across three services**, returns products with a search score, stock and price.

## Architecture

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

- **catalogue** (Go, gqlgen) owns `name`, `description`, `category` and the search score. It indexes 500 products into one Elasticsearch index and answers `search(q)` with a `multi_match` query (name weighted three times the description) and a synonym file applied at search time.
- **inventory** (Go, gqlgen, PostgreSQL) owns `stock`. It also serves the `Inventory.Availability` gRPC call.
- **pricing** (Go, gqlgen, PostgreSQL) owns `price`. Its `available` field is answered by calling inventory over gRPC.
- **gateway** is Apollo Router running a supergraph that is composed from the three schemas (`gateway/compose.mjs`, committed as `supergraph.graphql`).
- **restview** serves `GET /products/{id}` (spec in `openapi/openapi.yaml`) by sending one GraphQL query through the gateway, so REST and the graph return the same data.

## Stack and requirements

| Requirement | Where | Proof |
|---|---|---|
| Go microservices | `services/*` | [tests](../proof/phase1-local/logs/tests-go.txt) |
| GraphQL federation, supergraph | `gateway/`, `supergraph.graphql` | [query](../proof/phase1-local/screenshots/01-graphql.png), [composition check](../proof/phase1-local/logs/supergraph-composition.txt) |
| gRPC services | `proto/`, `gen/` | [grpc call](../proof/phase1-local/logs/grpc-call.txt), [buf lint](../proof/phase1-local/logs/buf-lint.txt) |
| OpenAPI documented REST | `openapi/` | [lint](../proof/phase1-local/logs/openapi-lint.txt), [REST equals graph](../proof/phase1-local/screenshots/05-rest-openapi.png) |
| Elasticsearch search | `services/catalogue` | [synonym search](../proof/phase1-local/screenshots/04-search-synonym.png) |
| PostgreSQL | `services/inventory`, `pricing` | Testcontainers tests in [tests-go.txt](../proof/phase1-local/logs/tests-go.txt) |
| Kubernetes and Helm | `charts/fedgraph` | [helm lint](../proof/phase1-local/logs/helm-lint.txt), [kind](../proof/phase1-local/screenshots/06-kind-helm.png) |
| CI/CD | `.github/workflows/ci.yml` | [CI run](../proof/phase1-local/screenshots/02-ci.png) |
| Terraform on Azure (GKE mapped to AKS) | `infra/` | [resources](../proof/phase2-cloud/resources.txt) |

## Proof

The federated query across the three subgraphs:

![One federated query](../proof/phase1-local/screenshots/01-graphql.png)

The gateway query plan: one fetch to catalogue, then inventory and pricing in parallel:

![Query plan](../proof/phase1-local/screenshots/03-query-plan.png)

A synonym query ("couch") finds sofas:

![Synonym search](../proof/phase1-local/screenshots/04-search-synonym.png)

The same query on AKS, and the cluster behind it:

![Cloud query](../proof/phase2-cloud/screenshots/01-cloud-graphql.png)

![Cloud pods](../proof/phase2-cloud/screenshots/02-cloud-pods.png)

After the capture, `scripts/destroy.sh` removed everything and [verify-destroyed.txt](../proof/phase3-destroy/verify-destroyed.txt) shows nothing billable left.

## What was hard

- **Federation without a Go gateway.** No maintained Go library plans federated queries, so the gateway is Apollo Router and the supergraph is composed in Node. Composition runs from the schema files, so CI checks it without a running service.
- **Synonyms need a file in the Elasticsearch config directory.** The same `config/synonyms.txt` is a Compose volume, a Helm ConfigMap and a Testcontainers file. The synonym filter is search-time only, because a synonym graph cannot be used when indexing.
- **Slow image pulls.** The router image comes from `ghcr.io` and took several minutes to pull inside kind and AKS, which dominates the cloud time.
- **One supergraph for three environments.** Subgraph URLs use service names (`http://catalogue:8080/query`), which exist in Compose, kind and AKS.
- **Parallel Testcontainers.** Starting three Docker clients at once failed once on Windows, so the integration layer runs package by package (`-p 1`).
- **A subscription that refuses the smallest sizes.** The AKS node is `Standard_FX2ms_v2` and `scripts/deploy.sh` tries several PostgreSQL SKUs in order.

## Cost

One AKS node (`Standard_FX2ms_v2`), one PostgreSQL Flexible Server (`GP_Standard_D2ds_v4`), a Basic registry, Key Vault and two public load balancer IPs, alive for about 30 minutes in southeastasia: roughly 1 USD.

## Reproduce

```bash
bash scripts/dev-up.sh && bash scripts/test-all.sh && bash scripts/dev-down.sh   # local
az login
bash scripts/deploy.sh && bash scripts/cloud-test.sh && bash scripts/capture-proof.sh phase2
bash scripts/destroy.sh && bash scripts/verify-destroyed.sh
```
